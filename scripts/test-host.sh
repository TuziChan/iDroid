#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-or-later

# Builds and runs the host-side tests (tests/host) on the device.
set -e
cd "$(dirname "$0")/.."
IDROID_TARGET=shell
export IDROID_TARGET
. scripts/device.sh
. scripts/target.sh
if dsystem; then
  IDROID_PROFILE_READONLY=1 scripts/install-profile.sh
else
  scripts/install-profile.sh
fi
export ANDROID_SERIAL="${ANDROID_SERIAL:-emulator-5554}"
NDK="${ANDROID_NDK:-$HOME/dev/env/android-sdk/ndk/29.0.14206865}"
CXX="$(ls -d "$NDK"/toolchains/llvm/prebuilt/*/bin | head -1)/clang++"
mkdir -p build/host
"$CXX" --target=aarch64-linux-android33 -std=gnu++20 -O2 -static -fno-exceptions -fno-rtti \
  tests/host/locktest.cpp kernel/shm.cpp -o build/host/locktest
"$CXX" --target=aarch64-linux-android33 -std=gnu++20 -O2 -static -fno-exceptions -fno-rtti \
  -I kernel tests/host/profiletest.cpp kernel/guest_profile.cpp kernel/guest_profile_wire.cpp kernel/path.cpp kernel/log.cpp kernel/darwin.cpp \
  -o build/host/profiletest
adb push -q build/host/locktest /data/local/tmp/idroid/locktest >/dev/null
adb shell /data/local/tmp/idroid/locktest
adb push -q build/host/profiletest /data/local/tmp/idroid/profiletest >/dev/null
adb shell /data/local/tmp/idroid/profiletest /data/local/tmp/idroid/root
