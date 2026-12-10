#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-or-later

# Target/profile tests that need no device or iOS SDK. On Windows, run in Git Bash with Go
# and a MinGW gcc/g++ on PATH (the normal Mac/Linux build needs no extra C toolchain).
set -e
cd "$(dirname "$0")/.."
ROOT=$(pwd)
export CGO_ENABLED=1
(cd tools/fwprep && go test ./...)
scripts/build-fwprep.sh host
FWPREP=build/host/fwprep
CXX=${CXX:-c++}
OUT=build/host
"$FWPREP" validate -target firmware/targets/ios27-24b156-iphone14,7.json
"$FWPREP" profile -target firmware/targets/ios27-24b156-iphone14,7.json -out "$OUT/guest-profile.bin"
IDROID_WRITE_IPAD_FIXTURE="$ROOT/$OUT/ipad-profile.bin" go test -C tools/fwprep -run TestIpadProfileFixture
"$CXX" -std=c++20 -Wall -Wextra -I kernel tests/host/wiretest.cpp kernel/guest_profile_wire.cpp \
  -o "$OUT/wiretest"
"$OUT/wiretest" "$OUT/guest-profile.bin" "$OUT/ipad-profile.bin"
