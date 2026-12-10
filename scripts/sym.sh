#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-or-later

# Symbolizes guest addresses against the firmware's shared cache: scripts/sym.sh ADDR...
cd "$(dirname "$0")/.."
. scripts/target.sh
scripts/build-fwprep.sh host
CACHE_DIR=$(target_value cacheDirectory)
CACHE_BASENAME=$(target_value cacheBasename)
C="$CACHE_DIR/$CACHE_BASENAME"
for a in "$@"; do printf '%s ' "$a"; ipsw dyld a2s "$C" "$a" 2>/dev/null | tail -1; done
