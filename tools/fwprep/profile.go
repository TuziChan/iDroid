// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// A target is the only description of an immutable firmware and the virtual device it runs
// as. The Android app reads the same JSON; fwprep turns it into the small binary profile
// consumed by ikernel (kernel/guest_profile.h).
type target struct {
	SchemaVersion int    `json:"schemaVersion"`
	ID            string `json:"id"`
	OS            struct {
		Personality     string `json:"personality"`
		Version         string `json:"version"`
		Build           string `json:"build"`
		DarwinRelease   string `json:"darwinRelease"`
		DarwinVersion   string `json:"darwinVersion"`
		Hostname        string `json:"hostname"`
		ReleaseType     string `json:"releaseType"`
		BootProgram     string `json:"bootProgram"`
		DyldPath        string `json:"dyldPath"`
		CryptexRoot     string `json:"cryptexRoot"`
		CryptexHostPath string `json:"cryptexHostPath"`
		LaunchdJobCache string `json:"launchdJobCache"`
	} `json:"os"`
	Device struct {
		Product            string `json:"product"`
		Name               string `json:"name"`
		Board              string `json:"board"`
		TargetType         string `json:"targetType"`
		JetsamProductType  string `json:"jetsamProductType"`
		PlatformClass      string `json:"platformClass"`
		DisplayNode        string `json:"displayNode"`
		SerialNumber       string `json:"serialNumber"`
		MlbSerialNumber    string `json:"mlbSerialNumber"`
		RegionInfo         string `json:"regionInfo"`
		ModelNumber        string `json:"modelNumber"`
		RegulatoryModel    string `json:"regulatoryModelNumber"`
		PlatformUUID       string `json:"platformUuid"`
		ChipID             uint32 `json:"chipId"`
		BoardID            uint32 `json:"boardId"`
		CPUType            uint32 `json:"cpuType"`
		CPUSubtype         uint32 `json:"cpuSubtype"`
		CPUFamily          uint32 `json:"cpuFamily"`
		CPUSubfamily       uint32 `json:"cpuSubfamily"`
		PageSize           uint32 `json:"pageSize"`
		CacheLineSize      uint32 `json:"cacheLineSize"`
		L1InstructionCache uint32 `json:"l1InstructionCache"`
		L1DataCache        uint32 `json:"l1DataCache"`
		L2Cache            uint32 `json:"l2Cache"`
		Panel              struct {
			Width  uint32 `json:"width"`
			Height uint32 `json:"height"`
			PPI    uint32 `json:"ppi"`
			Scale  uint32 `json:"scale"`
		} `json:"panel"`
	} `json:"device"`
	ABI struct {
		Architecture         string `json:"architecture"`
		CacheBasename        string `json:"cacheBasename"`
		DyldHeaderVersion    uint32 `json:"dyldHeaderVersion"`
		DynamicRegionVersion uint32 `json:"dynamicRegionVersion"`
		OSRevision           uint32 `json:"osRevision"`
		KernelUUID           string `json:"kernelUuid"`
		BootSessionUUID      string `json:"bootSessionUuid"`
		CachePatchSet        string `json:"cachePatchSet"`
		IoKitLayout          string `json:"ioKitLayout"`
		CacheUUID            string `json:"cacheUuid"`
		Patches              []struct {
			Name       string   `json:"name"`
			GpuRestore bool     `json:"gpuRestore"`
			Address    uint64   `json:"address"`
			Expect     []uint32 `json:"expect"`
			Words      []uint32 `json:"words"`
			Restore    []uint32 `json:"restore"`
		} `json:"patches"`
		APFSVolumeRoles []uint32 `json:"apfsVolumeRoles"`
	} `json:"abi"`
	Capabilities map[string]bool `json:"capabilities"`
	Archive      struct {
		URL     string `json:"url"`
		Size    uint64 `json:"size"`
		Members []struct {
			Role           string `json:"role"`
			Path           string `json:"path"`
			CompressedSize uint64 `json:"compressedSize"`
		} `json:"members"`
	} `json:"archive"`
	Development struct {
		DeviceTree     string `json:"deviceTree"`
		CacheDirectory string `json:"cacheDirectory"`
	} `json:"development"`
	InstallWeights map[string]uint64 `json:"installWeights"`
	path           string
}

func loadTarget(path string) (*target, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	t := &target{path: path}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(t); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := t.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return t, nil
}

func cleanRelativePath(value string) bool {
	if value == "" || strings.HasPrefix(value, "/") || strings.Contains(value, `\`) || filepath.IsAbs(value) ||
		(len(value) >= 2 && ((value[0] >= 'A' && value[0] <= 'Z') || (value[0] >= 'a' && value[0] <= 'z')) && value[1] == ':') {
		return false
	}
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(value)))
	return clean == value && clean != "." && clean != ".." && !strings.HasPrefix(clean, "../")
}

func (t *target) validate() error {
	if t.SchemaVersion != 1 {
		return fmt.Errorf("schema version %d, this fwprep supports 1", t.SchemaVersion)
	}
	if t.ID == "" || t.ABI.Architecture != "arm64e" {
		return errors.New("an id and the arm64e architecture are required")
	}
	if t.OS.Version == "" || t.OS.Build == "" || t.OS.BootProgram == "" || t.OS.DyldPath == "" ||
		t.OS.CryptexRoot == "" || t.OS.CryptexHostPath == "" || t.ABI.CacheBasename == "" {
		return errors.New("the OS, dyld, cryptex and cache paths must all be present")
	}
	if !cleanRelativePath(t.OS.CryptexHostPath) || !cleanRelativePath(t.OS.LaunchdJobCache) {
		return errors.New("host output paths must be clean, relative paths inside the guest root")
	}
	if !strings.HasPrefix(t.OS.BootProgram, "/") || !strings.HasPrefix(t.OS.DyldPath, "/") ||
		!strings.HasPrefix(t.OS.CryptexRoot, "/") || strings.Contains(t.ABI.CacheBasename, "/") {
		return errors.New("guest paths must be absolute and the cache basename must not contain a slash")
	}
	if t.Device.Product == "" || t.Device.Board == "" || t.Device.Panel.Width == 0 ||
		t.Device.Panel.Height == 0 || t.Device.Panel.PPI == 0 || t.Device.Panel.Scale == 0 {
		return errors.New("a product, board and complete panel mode are required")
	}
	if t.Device.PageSize == 0 || t.Device.PageSize&(t.Device.PageSize-1) != 0 {
		return errors.New("page size must be a power of two")
	}
	if t.OS.Personality != "ios27-arm64e" && t.OS.Personality != "ipados27-arm64e" {
		return fmt.Errorf("unsupported personality %q", t.OS.Personality)
	}
	if t.Device.PageSize != 16384 {
		return fmt.Errorf("page size %d is unsupported: ikernel's current VM ABI requires 16 KiB", t.Device.PageSize)
	}
	if t.ABI.DyldHeaderVersion != 1378 || t.ABI.DynamicRegionVersion != 3 {
		return fmt.Errorf("unsupported dyld ABI %d/dynamic region %d", t.ABI.DyldHeaderVersion, t.ABI.DynamicRegionVersion)
	}
	if t.ABI.IoKitLayout != "ios27-iphone-v1" {
		return fmt.Errorf("unsupported IOKit/IOSurface layout %q", t.ABI.IoKitLayout)
	}
	if _, err := cacheUUID(t.ABI.CacheUUID); err != nil {
		return err
	}
	if len(t.ABI.Patches) > 16 || len(t.ABI.APFSVolumeRoles) > 16 {
		return errors.New("at most 16 patches and APFS roles are supported")
	}
	for i, p := range t.ABI.Patches {
		if p.Name == "" || p.Address&3 != 0 || len(p.Words) == 0 || len(p.Words) > 8 ||
			len(p.Expect) != len(p.Words) || len(p.Restore) != len(p.Words) {
			return fmt.Errorf("patch %d (%s): aligned address, name and 1..8 original/replacement/restored words required", i, p.Name)
		}
	}
	roles := map[string]bool{}
	names := map[string]bool{}
	for _, m := range t.Archive.Members {
		if m.Role != "system" && m.Role != "cryptex" && m.Role != "deviceTree" {
			return fmt.Errorf("unknown archive member role %q", m.Role)
		}
		if roles[m.Role] || m.Path == "" || m.CompressedSize == 0 {
			return fmt.Errorf("archive member %q is duplicate or incomplete", m.Role)
		}
		name := filepath.Base(m.Path)
		if names[name] {
			return fmt.Errorf("archive members share output name %q", name)
		}
		names[name] = true
		roles[m.Role] = true
	}
	if len(roles) != 3 || t.Archive.URL == "" || t.Archive.Size == 0 {
		return errors.New("the archive needs a URL, size and system, cryptex and deviceTree members")
	}
	for _, name := range []string{"system", "cryptex", "cache", "registry", "data"} {
		if t.InstallWeights[name] == 0 {
			return fmt.Errorf("install weight %q is missing", name)
		}
	}
	return nil
}

func (t *target) member(role string) string {
	for _, m := range t.Archive.Members {
		if m.Role == role {
			return m.Path
		}
	}
	return ""
}

func cacheUUID(text string) ([16]byte, error) {
	var uuid [16]byte
	compact := strings.ReplaceAll(text, "-", "")
	if len(compact) != 32 {
		return uuid, fmt.Errorf("cache UUID %q is not 16 bytes", text)
	}
	decoded, err := hex.DecodeString(compact)
	if err != nil {
		return uuid, fmt.Errorf("cache UUID: %w", err)
	}
	copy(uuid[:], decoded)
	return uuid, nil
}

func (t *target) cacheGuestDir() string {
	return t.OS.CryptexRoot + "/System/Library/Caches/com.apple.dyld"
}

func (t *target) cacheHostDir(root string) string {
	return filepath.Join(root, filepath.FromSlash(t.OS.CryptexHostPath), "System/Library/Caches/com.apple.dyld")
}

// profileHostPath is shared by install, app upgrades and development scripts.
func (t *target) profileHostPath(root string) string {
	return filepath.Join(root, "System/Library/Caches/idroid/guest-profile.bin")
}

func ensureTargetRoot(t *target, root string) error {
	marker := filepath.Join(root, "System/Library/Caches/idroid/target.json")
	b, err := os.ReadFile(marker)
	if os.IsNotExist(err) {
		cache := filepath.Join(t.cacheHostDir(root), t.ABI.CacheBasename)
		if _, cacheErr := os.Stat(cache); cacheErr == nil {
			// Verify an old root's actual firmware before claiming it with a marker.
			return checkCacheUUIDFile(t, cache)
		} else if !os.IsNotExist(cacheErr) {
			return cacheErr
		} else if _, bootErr := os.Stat(filepath.Join(root, filepath.FromSlash(t.OS.BootProgram))); bootErr == nil {
			return fmt.Errorf("existing root has no shared cache for target %s", t.ID)
		}
		return nil
	}
	if err != nil {
		return err
	}
	var old struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(b, &old); err != nil {
		return fmt.Errorf("%s: cannot identify the existing root: %w", marker, err)
	}
	if old.ID != "" && old.ID != t.ID {
		return fmt.Errorf("root belongs to target %s, not %s; use a separate root", old.ID, t.ID)
	}
	return nil
}

func targetFlag(fl *flag.FlagSet) *string {
	return fl.String("target", "", "firmware/targets/TARGET.json (required for a target-independent command)")
}

func targetFromFlag(path string) (*target, error) {
	if path == "" {
		return nil, errors.New("-target is required; pass firmware/targets/TARGET.json")
	}
	return loadTarget(path)
}

// put32 keeps the on-disk format explicitly little-endian on every build host.
func put32(b *bytes.Buffer, values ...uint32) {
	for _, v := range values {
		_ = binary.Write(b, binary.LittleEndian, v)
	}
}

func encodeGuestProfile(t *target) ([]byte, error) {
	if err := t.validate(); err != nil {
		return nil, err
	}
	const stringCount = 22
	const maxPatches = 16
	const maxWords = 8
	var b bytes.Buffer
	put32(&b, 0x50504749)
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))
	_ = binary.Write(&b, binary.LittleEndian, uint16(0))
	put32(&b, 0, stringCount, uint32(len(t.ABI.Patches)), t.ABI.OSRevision,
		t.Device.CPUType, t.Device.CPUSubtype, t.Device.CPUFamily, t.Device.CPUSubfamily,
		t.Device.PageSize, t.Device.CacheLineSize, t.Device.L1InstructionCache, t.Device.L1DataCache,
		t.Device.L2Cache, t.Device.Panel.Width, t.Device.Panel.Height, t.Device.Panel.PPI, t.Device.Panel.Scale,
		t.Device.ChipID, t.Device.BoardID)
	capNames := []string{"wifi", "cellular", "sep", "extendedApfs", "xart", "touchscreen", "buttons", "speaker"}
	var caps uint32
	for i, name := range capNames {
		if t.Capabilities[name] {
			caps |= 1 << i
		}
	}
	put32(&b, caps, t.ABI.DyldHeaderVersion, t.ABI.DynamicRegionVersion,
		uint32(len(t.ABI.APFSVolumeRoles)), 0, 0, 0, 0, 0)
	uuid, err := cacheUUID(t.ABI.CacheUUID)
	if err != nil {
		return nil, err
	}
	b.Write(uuid[:])
	roles := make([]uint32, 16)
	copy(roles, t.ABI.APFSVolumeRoles)
	put32(&b, roles...)
	strings := []string{t.ID, t.OS.Personality, t.OS.Version, t.OS.Build, t.OS.DarwinRelease,
		t.OS.DarwinVersion, t.OS.Hostname, t.OS.ReleaseType, t.OS.BootProgram, t.OS.DyldPath,
		t.OS.CryptexRoot, t.cacheGuestDir(), t.ABI.CacheBasename, t.Device.Product, t.Device.Name,
		t.Device.Board, t.Device.TargetType, t.Device.JetsamProductType, t.ABI.KernelUUID,
		t.ABI.BootSessionUUID, t.ABI.CachePatchSet, t.ABI.IoKitLayout}
	if len(strings) != stringCount {
		return nil, errors.New("internal profile string count mismatch")
	}
	var pool bytes.Buffer
	for _, s := range strings {
		put32(&b, uint32(pool.Len()))
		pool.WriteString(s)
		pool.WriteByte(0)
	}
	for _, p := range t.ABI.Patches {
		_ = binary.Write(&b, binary.LittleEndian, p.Address)
		flags := uint32(0)
		if p.GpuRestore {
			flags = 1
		}
		put32(&b, uint32(len(p.Words)), flags)
		for _, words := range [][]uint32{p.Expect, p.Words, p.Restore} {
			padded := make([]uint32, maxWords)
			copy(padded, words)
			put32(&b, padded...)
		}
	}
	for i := len(t.ABI.Patches); i < maxPatches; i++ {
		put32(&b, make([]uint32, 28)...)
	}
	b.Write(pool.Bytes())
	outBytes := b.Bytes()
	binary.LittleEndian.PutUint16(outBytes[6:], uint16(binary.Size(profileHeaderForSize{})))
	binary.LittleEndian.PutUint32(outBytes[8:], uint32(len(outBytes)))
	return outBytes, nil
}

func writeGuestProfile(t *target, out string) error {
	outBytes, err := encodeGuestProfile(t)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	tmp := out + ".tmp"
	if err := os.WriteFile(tmp, outBytes, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, out); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// Only used for binary.Size of the fixed part (all fields have fixed widths).
type profileHeaderForSize struct {
	Magic                         uint32
	Version, HeaderSize           uint16
	TotalSize, StringCount        uint32
	PatchCount, OSRevision        uint32
	CPUType, CPUSubtype           uint32
	CPUFamily, CPUSubfamily       uint32
	PageSize, CacheLineSize       uint32
	L1I, L1D, L2                  uint32
	Width, Height, PPI, Scale     uint32
	ChipID, BoardID, Capabilities uint32
	DyldVersion, DynamicVersion   uint32
	APFSCount                     uint32
	Reserved                      [5]uint32
	CacheUUID                     [16]byte
	APFSRoles                     [16]uint32
	Strings                       [22]uint32
	Patches                       [16]struct {
		Address         uint64
		Count, Reserved uint32
		Expect, Words   [8]uint32
		Restore         [8]uint32
	}
}

func writeTargetManifest(t *target, root string) error {
	manifest, err := os.ReadFile(t.path)
	if err != nil {
		return err
	}
	dir := filepath.Dir(t.profileHostPath(root))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	out := filepath.Join(dir, "target.json")
	tmp := out + ".tmp"
	if err := os.WriteFile(tmp, manifest, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, out); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

func guestProfileBytes(t *target) ([]byte, error) {
	return encodeGuestProfile(t)
}

func checkRootProfile(t *target, root string) error {
	if err := ensureTargetRoot(t, root); err != nil {
		return err
	}
	marker := filepath.Join(filepath.Dir(t.profileHostPath(root)), "target.json")
	if _, err := os.Stat(marker); err != nil {
		return fmt.Errorf("the running root has no target marker: %w", err)
	}
	want, err := guestProfileBytes(t)
	if err != nil {
		return err
	}
	have, err := os.ReadFile(t.profileHostPath(root))
	if err != nil {
		return fmt.Errorf("read the running root's profile: %w", err)
	}
	if !bytes.Equal(have, want) {
		return fmt.Errorf("the running root's profile differs from target %s; stop it before changing targets", t.ID)
	}
	return checkCacheUUIDFile(t, filepath.Join(t.cacheHostDir(root), t.ABI.CacheBasename))
}

func profileCmd(args []string) error {
	fl := flag.NewFlagSet("profile", flag.ExitOnError)
	targetPath := targetFlag(fl)
	out := fl.String("out", "", "output profile (default ROOT/System/Library/Caches/idroid/guest-profile.bin)")
	root := fl.String("root", "", "guest root, unless -out is given")
	checkRoot := fl.Bool("check-root", false, "only verify ROOT's existing profile and cache, changing nothing")
	fl.Parse(args)
	t, err := targetFromFlag(*targetPath)
	if err != nil {
		return err
	}
	if *checkRoot {
		if *root == "" || *out != "" || fl.NArg() != 0 {
			return errors.New("usage: fwprep profile -target TARGET.json -root ROOT -check-root")
		}
		return checkRootProfile(t, *root)
	}
	if *root != "" {
		if err := ensureTargetRoot(t, *root); err != nil {
			return err
		}
	}
	if *out == "" && *root != "" {
		*out = t.profileHostPath(*root)
	}
	if *out == "" || fl.NArg() != 0 {
		return errors.New("usage: fwprep profile -target TARGET.json [-root ROOT | -out FILE]")
	}
	if err := writeGuestProfile(t, *out); err != nil {
		return err
	}
	if *root != "" {
		return writeTargetManifest(t, *root)
	}
	return nil
}

func printCmd(args []string) error {
	fl := flag.NewFlagSet("print", flag.ExitOnError)
	targetPath := targetFlag(fl)
	fl.Parse(args)
	t, err := targetFromFlag(*targetPath)
	if err != nil {
		return err
	}
	if fl.NArg() != 1 {
		return errors.New("usage: fwprep print -target TARGET.json FIELD")
	}
	switch fl.Arg(0) {
	case "id":
		fmt.Println(t.ID)
	case "bootProgram":
		fmt.Println(t.OS.BootProgram)
	case "deviceTree":
		fmt.Println(t.Development.DeviceTree)
	case "cacheDirectory":
		fmt.Println(t.Development.CacheDirectory)
	case "cacheBasename":
		fmt.Println(t.ABI.CacheBasename)
	case "panelMode":
		fmt.Printf("%dx%d\n", t.Device.Panel.Width, t.Device.Panel.Height)
	default:
		return fmt.Errorf("unknown target field %q", fl.Arg(0))
	}
	return nil
}

func validateCmd(args []string) error {
	fl := flag.NewFlagSet("validate", flag.ExitOnError)
	targetPath := targetFlag(fl)
	fl.Parse(args)
	t, err := targetFromFlag(*targetPath)
	if err != nil {
		return err
	}
	if fl.NArg() != 0 {
		return errors.New("usage: fwprep validate -target TARGET.json")
	}
	fmt.Printf("target %s: %s %s (%s), %s %s, panel %dx%d@%dx\n", t.ID, t.OS.Personality,
		t.OS.Version, t.OS.Build, t.Device.Name, t.Device.Product, t.Device.Panel.Width,
		t.Device.Panel.Height, t.Device.Panel.Scale)
	return nil
}
