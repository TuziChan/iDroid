#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-or-later

# Builds the Android app (app/) into build/apk/idroid.apk with the SDK's command line
# tools (no Gradle). The app carries ikernel (build/android/ikernel, scripts/build.sh) as
# a native library: the one place in a package an app may execute a file from.
# Debuggable, so that run-as can put the firmware into its data directory.
set -e
cd "$(dirname "$0")/.."
SDK="${ANDROID_HOME:-$HOME/dev/env/android-sdk}"
BT="$SDK/build-tools/$(ls "$SDK/build-tools" | sort -V | tail -1)"
JAR="$SDK/platforms/android-36/android.jar"
D8="$BT/d8"
APKSIGNER="$BT/apksigner"
java_path() { command -v cygpath >/dev/null && cygpath -w "$1" || printf '%s\n' "$1"; }
[ -x "$D8" ] || [ ! -f "$D8.bat" ] || D8="$D8.bat"
[ -x "$APKSIGNER" ] || [ ! -f "$APKSIGNER.bat" ] || APKSIGNER="$APKSIGNER.bat"
O=build/apk
# The version, from git: the name is the last tag's ("v0.3" makes 0.3), with what came after
# it as git describe says it ("0.3-2-gabc1234", "-dirty" with uncommitted changes); the code
# is the number of commits, which only grows. Without git (a source archive) VERSION_NAME and
# VERSION_CODE give them.
if [ -z "$VERSION_NAME" ]; then
  VERSION_NAME="$(git describe --tags --match 'v[0-9]*' --dirty 2>/dev/null | sed 's/^v//')"
  [ -n "$VERSION_NAME" ] || { VERSION_NAME=0.0-unknown; echo "build-apk.sh: no git tag: version $VERSION_NAME"; }
fi
if [ -z "$VERSION_CODE" ]; then
  VERSION_CODE="$(git rev-list --count HEAD 2>/dev/null)"
  [ -n "$VERSION_CODE" ] || { VERSION_CODE=1; echo "build-apk.sh: no git history: version code 1"; }
fi
rm -rf "$O" && mkdir -p "$O/classes" "$O/dex" "$O/gen"
"$BT/aapt2" compile --dir app/res -o "$O/res.zip"
"$BT/aapt2" link --debug-mode -o "$O/base.apk" -I "$JAR" --manifest app/AndroidManifest.xml --java "$O/gen" \
  --version-code "$VERSION_CODE" --version-name "$VERSION_NAME" "$O/res.zip"
mkdir -p "$O/assets/firmware/targets"
cp firmware/targets/*.json "$O/assets/firmware/targets/"
jar uf "$(java_path "$O/base.apk")" -C "$(java_path "$O")" assets/firmware
javac --release 8 -Xlint:-options -cp "$JAR" -d "$O/classes" $(find app/src "$O/gen" -name '*.java')
if command -v cygpath >/dev/null; then
  find "$O/classes" -name '*.class' -exec cygpath -w {} \; > "$O/classes.args"
else
  find "$O/classes" -name '*.class' > "$O/classes.args"
fi
"$D8" --lib "$(java_path "$JAR")" --min-api 26 --output "$(java_path "$O/dex")" "@$(java_path "$O/classes.args")"
jar uf "$(java_path "$O/base.apk")" -C "$(java_path "$O/dex")" classes.dex
mkdir -p "$O/lib/arm64-v8a"
cp build/android/ikernel "$O/lib/arm64-v8a/libikernel.so"
# The display link's two native pieces: the app's library and the relay a host of another user
# runs as the app's (tools/display-relay.c), a program named as a library so that it is unpacked.
NDK="${ANDROID_NDK:-$SDK/ndk/29.0.14206865}"
CC="$NDK/toolchains/llvm/prebuilt/$(ls "$NDK/toolchains/llvm/prebuilt" | head -1)/bin/aarch64-linux-android29-clang"
mkdir -p "$O/obj"
"$CC" -O2 -Wall -Wextra -fPIC -c app/jni/display.c -o "$O/obj/display.o"
"${CC}++" -O2 -Wall -Wextra -fPIC -c app/jni/host.cpp -o "$O/obj/host.o"
"${CC}++" -shared -o "$O/lib/arm64-v8a/libidroidpanel.so" "$O/obj/display.o" "$O/obj/host.o" \
  -landroid -lnativewindow -llog -ldl
"$CC" -O2 -Wall -Wextra -fPIE -pie -o "$O/lib/arm64-v8a/libidroidrelay.so" tools/display-relay.c
# The shared C++ runtime the JNI and GPU libraries link against.
cp "$NDK/toolchains/llvm/prebuilt/$(ls "$NDK/toolchains/llvm/prebuilt" | head -1)/sysroot/usr/lib/aarch64-linux-android/libc++_shared.so"   "$O/lib/arm64-v8a/"
jar uf "$(java_path "$O/base.apk")" -C "$(java_path "$O")" lib/arm64-v8a
# Hardware rendering, where it is built (scripts/build-gpu.sh; gpu/README.md): the GPU's
# host, its library and the library's compile helper, programs named as libraries like
# ikernel, without their debug information; and iOS's side, the Metal bundle, as assets
# the app puts into the root (app/src/.../Gpu.java).
if [ -f build/gpu/host/bin/gpu-host ] && [ -d build/gpu/bundle/reims-graphics.bundle ]; then
  STRIP="$(dirname "$CC")/llvm-strip"
  "$STRIP" -o "$O/lib/arm64-v8a/libgpuhost.so" build/gpu/host/bin/gpu-host
  "$STRIP" -o "$O/lib/arm64-v8a/libreims_vgpu.so" build/gpu/host/lib/libreims_vgpu.so
  "$STRIP" -o "$O/lib/arm64-v8a/libreims_vgpu_compile.so" build/gpu/host/bin/reims-vgpu-compile
  mkdir -p "$O/assets/gpu"
  cp -R build/gpu/bundle/reims-graphics.bundle "$O/assets/gpu/"
  jar uf "$(java_path "$O/base.apk")" -C "$(java_path "$O")" lib/arm64-v8a \
    -C "$(java_path "$O")" assets/gpu
else
  echo "build-apk.sh: no build/gpu: the app will draw on the CPU"
fi
# The firmware's preparation on the device (tools/fwprep, Go with cgo for LZFSE): what the
# app's first-run guide runs after the download (app/src/.../FirmwareInstall.java).
command -v go >/dev/null || { echo "build-apk.sh: Go is required for fwprep and every app boot" >&2; exit 1; }
scripts/build-fwprep.sh android
cp build/android/fwprep "$O/lib/arm64-v8a/libfwprep.so"
jar uf "$(java_path "$O/base.apk")" -C "$(java_path "$O")" lib/arm64-v8a/libfwprep.so
# The licenses of what it links, Go's and the modules' (the module cache writes a capital
# as "!" and the small letter), for the settings' license page (SettingsActivity).
MODS="$(go env GOMODCACHE)"
mkdir -p "$O/assets"
{
  echo "== Go $(go env GOVERSION)"; cat "$(go env GOROOT)/LICENSE"; echo
  go version -m build/android/fwprep | awk '$1 == "dep" { print $2, $3 }' | while read -r mod ver; do
    dir="$MODS/$(echo "$mod" | sed 's/[A-Z]/!&/g' | tr 'A-Z' 'a-z')@$ver"
    lic="$(ls "$dir"/LICENSE* "$dir"/LICENCE* "$dir"/COPYING* "$dir"/UNLICENSE* 2>/dev/null | head -1)"
    echo "== $mod $ver"
    if [ -n "$lic" ]; then cat "$lic"; else echo "(no license file: https://pkg.go.dev/$mod@$ver)"; fi
    echo
  done
} > "$O/assets/NOTICES.txt"
jar uf "$(java_path "$O/base.apk")" -C "$(java_path "$O")" assets/NOTICES.txt
# The speaker's driver (scripts/build-audio.sh), which the app puts into the root at every boot
# (app/src/.../GuestFiles.java).
if [ -f build/guest-audio/iDroidAudio.driver/iDroidAudio ]; then
  mkdir -p "$O/assets/audio"
  cp -R build/guest-audio/iDroidAudio.driver "$O/assets/audio/"
  jar uf "$(java_path "$O/base.apk")" -C "$(java_path "$O")" assets/audio
else
  echo "build-apk.sh: no build/guest-audio: iOS will have no sound device"
fi
# GuestFiles installs the bundled daemons in /usr/libexec and registers their jobs.
mkdir -p "$O/assets/daemons"
for daemon in build/guest-installer/idroid-installd build/guest-dns/idroid-dns; do
  if [ -f "$daemon" ]; then
    cp "$daemon" "$O/assets/daemons/"
  else
    echo "build-apk.sh: no $daemon"
  fi
done
jar uf "$(java_path "$O/base.apk")" -C "$(java_path "$O")" assets/daemons
# The app's own license, for the settings' license page.
mkdir -p "$O/assets" && cp LICENSE "$O/assets/LICENSE"
jar uf "$(java_path "$O/base.apk")" -C "$(java_path "$O")" assets/LICENSE
"$BT/zipalign" -f 4 "$O/base.apk" "$O/aligned.apk"
[ -f "$O/aligned.apk" ]
# One signing key for every build, so a new build installs over the last one.
KS=build/debug.keystore
[ -f "$KS" ] || keytool -genkeypair -keystore "$KS" -storepass android -keypass android -alias debug -keyalg RSA \
  -keysize 2048 -validity 10000 -dname "CN=iDroid debug" >/dev/null 2>&1
"$APKSIGNER" sign --ks "$(java_path "$KS")" --ks-pass pass:android --key-pass pass:android \
  --out "$(java_path "$O/idroid.apk")" "$(java_path "$O/aligned.apk")"
ls -l "$O/idroid.apk"
echo "build-apk.sh: version $VERSION_NAME ($VERSION_CODE)"
