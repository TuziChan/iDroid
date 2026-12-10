#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-or-later

# Builds and runs host-side tests in the selected IDROID_TARGET=shell|app root.
set -e
cd "$(dirname "$0")/.."
. scripts/device.sh
. scripts/target.sh
if dsystem; then
  IDROID_PROFILE_READONLY=1 scripts/install-profile.sh
else
  scripts/install-profile.sh
fi
NDK="${ANDROID_NDK:-$HOME/dev/env/android-sdk/ndk/29.0.14206865}"
CXX="$(ls -d "$NDK"/toolchains/llvm/prebuilt/*/bin | head -1)/clang++"
mkdir -p build/host
"$CXX" --target=aarch64-linux-android33 -std=gnu++20 -O2 -static -fno-exceptions -fno-rtti \
  tests/host/locktest.cpp kernel/shm.cpp -o build/host/locktest
"$CXX" --target=aarch64-linux-android33 -std=gnu++20 -O2 -static -fno-exceptions -fno-rtti \
  -I kernel tests/host/profiletest.cpp kernel/guest_profile.cpp kernel/guest_profile_wire.cpp kernel/path.cpp kernel/log.cpp kernel/darwin.cpp \
  -o build/host/profiletest
dsh "mkdir -p $DEV/tests"
dput build/host/locktest $DEV/tests/locktest
dput build/host/profiletest $DEV/tests/profiletest
dsh "$DEV/tests/locktest"
dsh "$DEV/tests/profiletest $D/root"
