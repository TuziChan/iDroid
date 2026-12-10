// SPDX-License-Identifier: GPL-3.0-or-later

//go:build windows

package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

var (
	kernel32          = syscall.NewLazyDLL("kernel32.dll")
	createFileMapping = kernel32.NewProc("CreateFileMappingW")
	mapViewOfFile     = kernel32.NewProc("MapViewOfFile")
	unmapViewOfFile   = kernel32.NewProc("UnmapViewOfFile")
	flushViewOfFile   = kernel32.NewProc("FlushViewOfFile")
)

const (
	pageReadWrite = 0x04
	fileMapWrite  = 0x0002
)

func mapFile(path string, fn func(b []byte) error) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if info.Size() < 0x200 {
		return fmt.Errorf("%s: file is too small", path)
	}
	mapping, _, err := createFileMapping.Call(f.Fd(), 0, pageReadWrite, 0, 0, 0)
	if mapping == 0 {
		return err
	}
	defer syscall.CloseHandle(syscall.Handle(mapping))
	address, _, err := mapViewOfFile.Call(mapping, fileMapWrite, 0, 0, uintptr(info.Size()))
	if address == 0 {
		return err
	}
	defer func() {
		flushViewOfFile.Call(address, uintptr(info.Size()))
		unmapViewOfFile.Call(address)
	}()
	b := unsafe.Slice((*byte)(unsafe.Pointer(address)), int(info.Size()))
	return fn(b)
}
