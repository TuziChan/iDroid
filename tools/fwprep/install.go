// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/blacktop/go-plist"
)

// The selected target supplies the IPSW member names and destinations; this file contains
// only the preparation pipeline shared by iOS/iPadOS targets.

// install makes a root ikernel boots out of the downloaded members, in `root`, which must
// not exist yet or be what an interrupted install left (it is started over).
func install(args []string) error {
	fl := flag.NewFlagSet("install", flag.ExitOnError)
	targetPath := targetFlag(fl)
	firmware := fl.String("firmware", "", "directory of the downloaded members")
	root := fl.String("root", "", "the root to make")
	ikernel := fl.String("ikernel", "", "ikernel, which runs the firmware's newfs_apfs for the disk")
	local := fl.Bool("local-ipsw", false, "read a seekable IPSW on stdin or a passed descriptor")
	socket := fl.String("local-ipsw-socket", "", "private Unix socket for IPSW descriptor")
	keep := fl.Bool("keep", false, "keep the images afterwards")
	fl.Parse(args)
	t, err := targetFromFlag(*targetPath)
	if err != nil {
		return err
	}
	if *firmware == "" || *root == "" || *ikernel == "" {
		usage()
	}
	img := func(role string) string { return filepath.Join(*firmware, filepath.Base(t.member(role))) }
	open := func(role string) (*image, error) { return openImage(img(role)) }
	if *local {
		if err := os.MkdirAll(*firmware, 0700); err != nil {
			return err
		}
		source := os.Stdin
		if *socket != "" {
			var err error
			source, err = receiveFirmwareFD(*socket)
			if err != nil {
				return err
			}
			defer source.Close()
		}
		archive, err := openLocalIPSW(source, t)
		if err != nil {
			return err
		}
		tree, err := archive.tree()
		if err != nil {
			return err
		}
		// Keep the tiny device tree separate; large AEA members are never copied.
		if err := os.WriteFile(img("deviceTree")+".local", tree, 0600); err != nil {
			return err
		}
		defer os.Remove(img("deviceTree") + ".local")
		open = func(role string) (*image, error) {
			r, size, err := archive.section(t.member(role))
			if err != nil {
				return nil, err
			}
			return openImageSource(img(role), r, size)
		}
	}
	if err := os.RemoveAll(*root); err != nil {
		return err
	}

	// The System volume, with what restore leaves of the Data volume under private/var.
	step("system")
	im, err := open("system")
	if err != nil {
		return err
	}
	// The volume's root has a .file (a placeholder of the APFS driver's) no root has.
	err = extract(im, "", *root, func(rel string) bool { return rel == ".file" }, progressBytes)
	im.Close()
	if err != nil {
		return fmt.Errorf("system volume: %w", err)
	}

	// The OS cryptex, where the System volume's System/Cryptexes/OS points.
	step("cryptex")
	im, err = open("cryptex")
	if err != nil {
		return err
	}
	err = extract(im, "", filepath.Join(*root, filepath.FromSlash(t.OS.CryptexHostPath)), nil, progressBytes)
	im.Close()
	if err != nil {
		return fmt.Errorf("OS cryptex: %w", err)
	}

	step("cache")
	if err := prepareCache(t, t.cacheHostDir(*root), HostOptions(),
		func(done, total int) { fmt.Printf("progress %d %d\n", done, total) }); err != nil {
		return fmt.Errorf("shared cache: %w", err)
	}

	step("registry")
	reg := filepath.Join(*root, "System/Library/Caches/idroid/registry.bin")
	if err := os.MkdirAll(filepath.Dir(reg), 0o755); err != nil {
		return err
	}
	treePath := img("deviceTree")
	if *local {
		treePath += ".local"
	}
	if err := makeRegistry(t, treePath, reg); err != nil {
		return fmt.Errorf("registry: %w", err)
	}

	// newfs_apfs below is itself a guest under this ikernel, so the profile must exist before
	// prepareData starts it, including on a completely fresh root.
	if err := writeGuestProfile(t, t.profileHostPath(*root)); err != nil {
		return fmt.Errorf("guest profile: %w", err)
	}
	if err := writeTargetManifest(t, *root); err != nil {
		return err
	}
	step("data")
	if err := prepareData(t, *root, *ikernel, false); err != nil {
		return fmt.Errorf("data volume: %w", err)
	}

	// What scripts/demo.sh marks a root it installed with.
	for _, f := range []string{".system-volume", "private/var/.data-volume"} {
		if err := os.WriteFile(filepath.Join(*root, f), nil, 0o644); err != nil {
			return err
		}
	}
	if !*keep && !*local {
		for _, role := range []string{"system", "cryptex"} {
			os.Remove(img(role))
			os.Remove(img(role) + ".key")
		}
	}
	step("done")
	return nil
}

func step(name string) { fmt.Println("step", name) }

func progressBytes(files, bytes int64) { fmt.Printf("progress %d %d\n", bytes, files) }

func writePlist(path string, v any) error {
	b, err := plist.Marshal(v, plist.BinaryFormat)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func lastLines(b []byte, n int) string {
	lines := bytes.Split(bytes.TrimSpace(b), []byte("\n"))
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return string(bytes.Join(lines, []byte("\n")))
}
