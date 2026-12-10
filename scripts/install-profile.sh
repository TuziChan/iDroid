# SPDX-License-Identifier: GPL-3.0-or-later

# Installs the selected target's native profile through fwprep on the device. fwprep checks
# the existing target marker and atomically writes both files; scripts must not overwrite the
# marker themselves. Requires scripts/device.sh and scripts/target.sh to have been sourced.
set -e
cd "$(dirname "$0")/.."
. scripts/device.sh
. scripts/target.sh
scripts/build-fwprep.sh android
dsh "mkdir -p $DEV"
dput build/android/fwprep $DEV/fwprep
dput "$IDROID_TARGET_MANIFEST" $DEV/target.json
if [ "${IDROID_PROFILE_READONLY:-0}" = 1 ]; then
  dsh "$DEV/fwprep profile -target $DEV/target.json -root $D/root -check-root"
else
  dsh "$DEV/fwprep profile -target $DEV/target.json -root $D/root"
fi
