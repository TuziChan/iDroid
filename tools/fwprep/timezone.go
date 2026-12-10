// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The Data volume's clock follows the host's IANA zone. The firmware supplies the zoneinfo
// database; accepting a name only where it names a file there also keeps the link inside root.
func setTimeZone(root, zone string) error {
	if !cleanRelativePath(zone) {
		return fmt.Errorf("invalid time zone %q", zone)
	}
	rel := zone
	zoneinfo := filepath.Join(root, "private/var/db/timezone/zoneinfo")
	if target, err := os.Readlink(zoneinfo); err != nil ||
		strings.ReplaceAll(target, "\\", "/") != "/usr/share/zoneinfo.default" {
		return fmt.Errorf("time zone database is not a firmware link: %s (%q, %v)", zoneinfo, target, err)
	}
	database := filepath.Join(root, "usr/share/zoneinfo.default")
	info, err := os.Lstat(filepath.Join(database, filepath.FromSlash(rel)))
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("firmware has no time zone %q", zone)
	}
	link := filepath.Join(root, "private/var/db/timezone/localtime")
	want := "/var/db/timezone/zoneinfo/" + rel
	if have, err := os.Readlink(link); err == nil && have == want {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		return err
	}
	fresh := link + ".new"
	if err := os.Remove(fresh); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Symlink(want, fresh); err != nil {
		return err
	}
	if err := os.Rename(fresh, link); err != nil {
		os.Remove(fresh)
		return err
	}
	return nil
}

func timezoneCmd(args []string) error {
	fl := flag.NewFlagSet("timezone", flag.ExitOnError)
	root := fl.String("root", "", "the root")
	zone := fl.String("zone", "UTC", "an IANA time zone name")
	fl.Parse(args)
	if *root == "" || fl.NArg() != 0 {
		usage()
	}
	return setTimeZone(*root, *zone)
}
