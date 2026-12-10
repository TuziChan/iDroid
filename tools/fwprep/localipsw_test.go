// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
)

func TestLocalIPSW(t *testing.T) {
	names := []string{"Firmware/all_flash/DeviceTree.d27ap.im4p", "141-09773-235.dmg.aea", "141-10327-223.dmg.aea"}
	build := func(compressed bool, duplicate bool) []byte {
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		for i, name := range names {
			method := uint16(zip.Store)
			if i == 0 || compressed {
				method = zip.Deflate
			}
			f, e := w.CreateHeader(&zip.FileHeader{Name: name, Method: method})
			if e != nil {
				t.Fatal(e)
			}
			f.Write([]byte("abc"))
		}
		if duplicate {
			f, _ := w.Create(names[0])
			f.Write([]byte("abc"))
		}
		if e := w.Close(); e != nil {
			t.Fatal(e)
		}
		return b.Bytes()
	}
	raw := build(false, false)
	// The manifest's sizes are the archive's compressed ones: three bytes for the stored
	// members, whatever deflate makes of the device tree.
	wanted := []localMember{{name: names[0], stored: false}, {name: names[1], size: 3, stored: true},
		{name: names[2], size: 3, stored: true}}
	z, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range z.File {
		if f.Name == names[0] {
			wanted[0].size = f.CompressedSize64
		}
	}
	a, e := parseLocalIPSW(bytes.NewReader(raw), int64(len(raw)), wanted)
	if e != nil {
		t.Fatal(e)
	}
	tree, e := a.tree()
	if e != nil || string(tree) != "abc" {
		t.Fatal(tree, e)
	}
	r, n, e := a.section(names[1])
	if e != nil || n != 3 {
		t.Fatal(n, e)
	}
	b := make([]byte, 3)
	if _, e = r.ReadAt(b, 0); e != nil || string(b) != "abc" {
		t.Fatal(b, e)
	}
	if _, e = r.ReadAt(b, 3); e != io.EOF {
		t.Fatal(e)
	}
	// Corrupt the device tree CRC in the central directory, not an AEA member:
	// AEA integrity is checked by the decryptor during installation.
	a.members[names[0]].CRC32 ^= 1
	if _, e = a.tree(); e == nil {
		t.Fatal("device tree CRC corruption accepted")
	}
	for _, bad := range [][]byte{build(true, false), build(false, true)} {
		if _, e = parseLocalIPSW(bytes.NewReader(bad), int64(len(bad)), wanted); e == nil {
			t.Fatal("invalid archive accepted")
		}
	}
	// A member whose size is not the manifest's is refused.
	wanted[1].size = 4
	if _, e = parseLocalIPSW(bytes.NewReader(raw), int64(len(raw)), wanted); e == nil {
		t.Fatal("wrong-sized member accepted")
	}
}
