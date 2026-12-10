// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
)

// A member install reads out of a local IPSW: its path in the archive and its compressed
// size, as the target's manifest pins them. For a stored member the compressed size is the
// size; the device tree, the one deflated member, is checked by that size and its CRC.
type localMember struct {
	name   string
	size   uint64
	stored bool
}

// The members install reads, the device tree first; the images are read in place, so
// they must be stored, not compressed. Names and sizes come from the target's manifest.
func localMembersFor(t *target) []localMember {
	members := make([]localMember, 0, len(t.Archive.Members))
	for _, role := range []string{"deviceTree", "cryptex", "system"} {
		var size uint64
		for _, m := range t.Archive.Members {
			if m.Role == role {
				size = m.CompressedSize
			}
		}
		members = append(members, localMember{name: t.member(role), size: size, stored: role != "deviceTree"})
	}
	return members
}

type localIPSW struct {
	source   io.ReaderAt
	size     int64
	members  map[string]*zip.File
	treeName string
}

func openLocalIPSW(f *os.File, t *target) (*localIPSW, error) {
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, fmt.Errorf("local IPSW must be seekable: %w", err)
	}
	if size < 0 || uint64(size) != t.Archive.Size {
		return nil, fmt.Errorf("wrong IPSW size: %d (expected %d)", size, t.Archive.Size)
	}
	return parseLocalIPSW(f, size, localMembersFor(t))
}
func parseLocalIPSW(source io.ReaderAt, size int64, wanted []localMember) (*localIPSW, error) {
	z, err := zip.NewReader(source, size)
	if err != nil {
		return nil, err
	}
	if len(wanted) == 0 {
		return nil, fmt.Errorf("no members to read")
	}
	a := &localIPSW{source: source, size: size, members: map[string]*zip.File{}, treeName: wanted[0].name}
	for _, m := range wanted {
		for _, f := range z.File {
			if f.Name != m.name {
				continue
			}
			if a.members[m.name] != nil {
				return nil, fmt.Errorf("duplicate member %s", m.name)
			}
			a.members[m.name] = f
		}
		f := a.members[m.name]
		if f == nil || f.CompressedSize64 != m.size {
			return nil, fmt.Errorf("missing or wrong-sized member %s", m.name)
		}
		if m.stored && (f.Method != zip.Store || f.UncompressedSize64 != m.size) {
			return nil, fmt.Errorf("%s is compressed; direct reading requires ZIP Store", m.name)
		}
	}
	return a, nil
}
func (a *localIPSW) section(name string) (io.ReaderAt, int64, error) {
	f := a.members[name]
	if f == nil || f.Method != zip.Store {
		return nil, 0, fmt.Errorf("not a stored member: %s", name)
	}
	off, err := f.DataOffset()
	n := int64(f.UncompressedSize64)
	if err != nil || off < 0 || n < 0 || off > a.size || n > a.size-off {
		return nil, 0, fmt.Errorf("invalid member range: %s", name)
	}
	return io.NewSectionReader(a.source, off, n), n, nil
}
func (a *localIPSW) tree() ([]byte, error) {
	f := a.members[a.treeName]
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	b, err := io.ReadAll(io.LimitReader(r, int64(f.UncompressedSize64)+1))
	if err != nil {
		return nil, err
	}
	if uint64(len(b)) != f.UncompressedSize64 {
		return nil, fmt.Errorf("device tree size mismatch")
	}
	return b, nil
}
