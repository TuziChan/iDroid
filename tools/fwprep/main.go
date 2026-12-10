// SPDX-License-Identifier: GPL-3.0-or-later

// fwprep prepares the iOS firmware for iDroid: from the IPSW's members the app downloaded
// (app/src/.../FirmwareDownload.java) to the root ikernel boots. It is the one place each
// step is done, on the device and on a computer alike:
//
//	fwprep install -target TARGET.json -firmware DIR -root DIR -ikernel PATH  all of it
//	             [-local-ipsw[-socket PATH]] [-keep]                        (or a local IPSW)
//	fwprep cache -target TARGET.json [-from SRC | -patch-only] [-ldar] [-nopauth] DIR  shared cache
//	fwprep registry -target TARGET.json DEVICETREE OUT.bin                   IOKit registry
//	fwprep data -target TARGET.json -root DIR -ikernel PATH [-lockscreen]    Data volume
//	fwprep job -target TARGET.json -root DIR                                 own launchd jobs
//	                                                         job cache (launchd.go)
//	fwprep ls IMAGE.aea [PATH], extract, decrypt              looking into the images
//
// Progress goes to stdout, one line at a time, for the app to show:
//
//	step NAME          a step begins
//	progress N TOTAL   how far it is, in the step's own units
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "install":
		err = install(os.Args[2:])
	case "profile":
		err = profileCmd(os.Args[2:])
	case "validate":
		err = validateCmd(os.Args[2:])
	case "print":
		err = printCmd(os.Args[2:])
	case "ls":
		err = ls(os.Args[2:])
	case "extract":
		err = extractCmd(os.Args[2:])
	case "cache":
		err = cacheCmd(os.Args[2:])
	case "registry":
		err = registryCmd(os.Args[2:])
	case "data":
		err = dataCmd(os.Args[2:])
	case "timezone":
		err = timezoneCmd(os.Args[2:])
	case "decrypt":
		err = decryptCmd(os.Args[2:])
	case "job":
		err = jobCmd(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "fwprep:", err)
		fmt.Println("error", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: fwprep install -target TARGET.json -firmware DIR -root DIR -ikernel PATH
       fwprep validate -target TARGET.json
       fwprep print -target TARGET.json FIELD
       fwprep profile -target TARGET.json (-root ROOT | -out FILE) [-check-root]
       fwprep ls IMAGE [PATH]
       fwprep extract IMAGE DEST [PATH]
       fwprep decrypt IMAGE.aea OUT
       fwprep cache -target TARGET.json [-from SRC | -patch-only] [-ldar] [-nopauth] DIR
       fwprep registry -target TARGET.json DEVICETREE OUT.bin
       fwprep data -target TARGET.json -root DIR -ikernel PATH [-lockscreen]
       fwprep timezone -root DIR -zone Asia/Shanghai
       fwprep job -target TARGET.json -root DIR`)
	os.Exit(2)
}
