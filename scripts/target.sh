# SPDX-License-Identifier: GPL-3.0-or-later

# The firmware/device target, independent of IDROID_TARGET=shell|app (where it runs).
# Set IDROID_TARGET_MANIFEST and IDROID_DEVICE_TREE for another device/firmware.
IDROID_TARGET_MANIFEST="${IDROID_TARGET_MANIFEST:-firmware/targets/ios27-24b156-iphone14,7.json}"
IDROID_FWPREP_HOST="${IDROID_FWPREP_HOST:-build/host/fwprep}"
export IDROID_TARGET_MANIFEST
[ -f "$IDROID_TARGET_MANIFEST" ] || {
  echo "target manifest not found: $IDROID_TARGET_MANIFEST" >&2
  return 1 2>/dev/null || exit 1
}
if [ -z "${IDROID_DEVICE_TREE:-}" ] && [ "$IDROID_TARGET_MANIFEST" = firmware/targets/ios27-24b156-iphone14,7.json ]; then
  IDROID_DEVICE_TREE=work/fw/dt/d27ap.dtree
fi
export IDROID_DEVICE_TREE

target_value() {
  "$IDROID_FWPREP_HOST" print -target "$IDROID_TARGET_MANIFEST" "$1"
}
