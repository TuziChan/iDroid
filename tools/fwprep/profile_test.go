package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testTarget(t *testing.T) *target {
	t.Helper()
	target, err := loadTarget(filepath.FromSlash("../../firmware/targets/ios27-24b156-iphone14,7.json"))
	if err != nil {
		t.Fatal(err)
	}
	return target
}

func TestBaselineManifestAndProfile(t *testing.T) {
	target := testTarget(t)
	if target.Device.Product != "iPhone14,7" || target.OS.Build != "24B156" {
		t.Fatalf("wrong baseline identity: %s %s", target.Device.Product, target.OS.Build)
	}
	if len(target.ABI.Patches) != 2 || target.ABI.Patches[0].Address != 0x184301BB4 ||
		target.ABI.Patches[0].Words[0] != 0x140DBE09 ||
		target.ABI.Patches[1].Address != 0x1846BA540 || target.ABI.Patches[1].Restore[1] != 0xA9BE4FF4 {
		t.Fatal("the baseline's guarded QuartzCore patch set changed")
	}
	out := filepath.Join(t.TempDir(), "profile.bin")
	if err := writeGuestProfile(target, out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint32(b) != 0x50504749 || binary.LittleEndian.Uint16(b[4:]) != 1 {
		t.Fatal("profile magic/version mismatch")
	}
	headerSize := int(binary.LittleEndian.Uint16(b[6:]))
	if headerSize != 2080 || headerSize != binary.Size(profileHeaderForSize{}) || headerSize >= len(b) {
		t.Fatalf("profile header size %d, file %d", headerSize, len(b))
	}
	if int(binary.LittleEndian.Uint32(b[8:])) != len(b) {
		t.Fatal("profile total size mismatch")
	}
	var header profileHeaderForSize
	if err := binary.Read(bytes.NewReader(b[:headerSize]), binary.LittleEndian, &header); err != nil {
		t.Fatal(err)
	}
	const productString = 13
	offset := header.Strings[productString]
	product := b[headerSize+int(offset):]
	if !bytes.HasPrefix(product, []byte("iPhone14,7\x00")) {
		t.Fatalf("product string = %q", product)
	}
}

func TestIpadProfileFixture(t *testing.T) {
	if os.Getenv("IDROID_WRITE_IPAD_FIXTURE") == "" {
		t.Skip("fixture generation is requested by scripts/test-profiles.sh")
	}
	target := testTarget(t)
	target.ID = "ipados27-test-ipad"
	target.OS.Personality = "ipados27-arm64e"
	target.OS.Hostname = "iPad"
	target.Device.Product = "iPadTest,1"
	target.Device.Name = "iPad test target"
	target.Device.Panel.Width = 1668
	target.Device.Panel.Height = 2388
	target.Device.Panel.PPI = 265
	target.Device.Panel.Scale = 2
	if err := writeGuestProfile(target, os.Getenv("IDROID_WRITE_IPAD_FIXTURE")); err != nil {
		t.Fatal(err)
	}
}

func TestProfileCommandInstallsProfileAndMarker(t *testing.T) {
	root := t.TempDir()
	target := testTarget(t)
	if err := profileCmd([]string{"-target", target.path, "-root", root}); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{target.profileHostPath(root),
		filepath.Join(filepath.Dir(target.profileHostPath(root)), "target.json")} {
		if info, err := os.Stat(path); err != nil || info.Size() == 0 {
			t.Fatalf("profile artifact %s: %v", path, err)
		}
	}
	if err := ensureTargetRoot(target, root); err != nil {
		t.Fatal(err)
	}
}

func TestCheckRootProfileIsReadOnly(t *testing.T) {
	root := t.TempDir()
	target := testTarget(t)
	if err := profileCmd([]string{"-target", target.path, "-root", root}); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(target.cacheHostDir(root), target.ABI.CacheBasename)
	if err := os.MkdirAll(filepath.Dir(cache), 0o755); err != nil {
		t.Fatal(err)
	}
	header := make([]byte, 0x200)
	copy(header, "dyld_v1")
	uuid, _ := cacheUUID(target.ABI.CacheUUID)
	copy(header[0x58:], uuid[:])
	if err := os.WriteFile(cache, header, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkRootProfile(target, root); err != nil {
		t.Fatal(err)
	}
	profileBefore, _ := os.ReadFile(target.profileHostPath(root))
	markerBefore, _ := os.ReadFile(filepath.Join(filepath.Dir(target.profileHostPath(root)), "target.json"))
	other := testTarget(t)
	other.ID = "ipados-other"
	other.Device.Panel.Width = 1668
	if err := checkRootProfile(other, root); err == nil {
		t.Fatal("mismatched running target accepted")
	}
	profileAfter, _ := os.ReadFile(target.profileHostPath(root))
	markerAfter, _ := os.ReadFile(filepath.Join(filepath.Dir(target.profileHostPath(root)), "target.json"))
	if !bytes.Equal(profileBefore, profileAfter) || !bytes.Equal(markerBefore, markerAfter) {
		t.Fatal("read-only profile check modified the running root")
	}
}

func TestTargetRootCannotBeMixed(t *testing.T) {
	root := t.TempDir()
	first := testTarget(t)
	if err := os.MkdirAll(filepath.Dir(first.profileHostPath(root)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(first.profileHostPath(root)), "target.json"),
		[]byte(`{"id":"ios27-24b156-iphone14,7"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ensureTargetRoot(first, root); err != nil {
		t.Fatal(err)
	}
	second := testTarget(t)
	second.ID = "ipados-test"
	if err := ensureTargetRoot(second, root); err == nil {
		t.Fatal("a different target was allowed to overwrite the root")
	}
}

func TestSecondTargetNeedsNoGeneratorChange(t *testing.T) {
	target := testTarget(t)
	target.ID = "ipados-test"
	target.OS.Personality = "ipados27-arm64e"
	target.OS.Hostname = "iPad"
	target.Device.Product = "iPadTest,1"
	target.Device.Panel.Width = 1668
	target.Device.Panel.Height = 2388
	out := filepath.Join(t.TempDir(), "nested/profile.bin")
	if err := writeGuestProfile(target, out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var header profileHeaderForSize
	if err := binary.Read(bytes.NewReader(b), binary.LittleEndian, &header); err != nil {
		t.Fatal(err)
	}
	if got := header.Width; got != 1668 {
		t.Fatalf("second target panel width = %d", got)
	}
}

func TestManifestRejectsUnsafePatches(t *testing.T) {
	target := testTarget(t)
	target.ABI.Patches[0].Expect = nil
	if err := target.validate(); err == nil || !strings.Contains(err.Error(), "original") {
		t.Fatalf("missing instruction guard accepted: %v", err)
	}
	target = testTarget(t)
	target.ABI.CacheUUID = "00000000-0000-0000-0000-000000000000"
	if err := checkCacheUUID(target, make([]byte, 0x100)); err == nil {
		t.Fatal("invalid cache accepted")
	}
}

func TestApplyCodePatchesIsIdempotentAndGuarded(t *testing.T) {
	// One plain mapping at virtual 0x1000, file offset 0x40.
	b := make([]byte, 0x100)
	copy(b, "dyld_v1 arm64e")
	binary.LittleEndian.PutUint32(b[0x10:], 0x20)
	binary.LittleEndian.PutUint32(b[0x14:], 1)
	binary.LittleEndian.PutUint64(b[0x20:], 0x1000)
	binary.LittleEndian.PutUint64(b[0x28:], 0x40)
	binary.LittleEndian.PutUint64(b[0x30:], 0x40)
	patch := codePatch{addr: 0x1010, expect: []uint32{0x11223344}, words: []uint32{0x55667788}}
	binary.LittleEndian.PutUint32(b[0x50:], patch.expect[0])
	for i := 0; i < 2; i++ {
		n, err := applyCodePatches(b, []codePatch{patch})
		if err != nil || n != 1 || binary.LittleEndian.Uint32(b[0x50:]) != patch.words[0] {
			t.Fatalf("apply %d: n=%d err=%v word=%#x", i, n, err, binary.LittleEndian.Uint32(b[0x50:]))
		}
	}
	binary.LittleEndian.PutUint32(b[0x50:], 0xdeadbeef)
	if _, err := applyCodePatches(b, []codePatch{patch}); err == nil {
		t.Fatal("unexpected original instruction was patched")
	}
}

func TestMapFileWritesThrough(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.bin")
	b := make([]byte, 0x200)
	copy(b, "dyld_v1")
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := mapFile(path, func(mapped []byte) error {
		copy(mapped[0x80:], []byte("profile"))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got[0x80:0x87]) != "profile" {
		t.Fatalf("mapping did not write through: %q", got[0x80:0x87])
	}
}

func TestCacheUUID(t *testing.T) {
	target := testTarget(t)
	b := make([]byte, 0x100)
	copy(b, "dyld_v1")
	uuid, _ := cacheUUID(target.ABI.CacheUUID)
	copy(b[0x58:], uuid[:])
	if err := checkCacheUUID(target, b); err != nil {
		t.Fatal(err)
	}
	b[0x58] ^= 1
	if err := checkCacheUUID(target, b); err == nil {
		t.Fatal("wrong cache UUID accepted")
	}
}
