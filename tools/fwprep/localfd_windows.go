// SPDX-License-Identifier: GPL-3.0-or-later

//go:build windows

package main

import (
	"errors"
	"os"
)

// The descriptor handoff runs on the device (Android); a Windows host cannot serve it.
func receiveFirmwareFD(path string) (*os.File, error) {
	return nil, errors.New("a local IPSW descriptor handoff needs the Android device")
}
