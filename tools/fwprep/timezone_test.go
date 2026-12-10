// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetTimeZone(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "private/var/db/timezone"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("\\usr\\share\\zoneinfo.default", filepath.Join(root, "private/var/db/timezone/zoneinfo")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "usr/share/zoneinfo.default/Asia"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "usr/share/zoneinfo.default/Asia/Shanghai"), []byte("TZif"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "private/var/db/timezone/localtime")
	if err := os.Symlink("/var/db/timezone/zoneinfo/UTC", link); err != nil {
		t.Fatal(err)
	}
	if err := setTimeZone(root, "Asia/Shanghai"); err != nil {
		t.Fatal(err)
	}
	got, err := os.Readlink(link)
	got = filepath.ToSlash(got)
	if err != nil || got != "/var/db/timezone/zoneinfo/Asia/Shanghai" {
		t.Fatalf("localtime = %q, %v", got, err)
	}
	if err := setTimeZone(root, "Asia/Shanghai"); err != nil {
		t.Fatal(err)
	}
	for _, zone := range []string{"../UTC", "/etc/localtime", "C:/UTC", "Missing/Zone"} {
		if err := setTimeZone(root, zone); err == nil {
			t.Fatalf("accepted invalid or unavailable zone %q", zone)
		}
	}
	if got, _ := os.Readlink(link); filepath.ToSlash(got) != "/var/db/timezone/zoneinfo/Asia/Shanghai" {
		t.Fatalf("failed update replaced localtime: %q", got)
	}
}
