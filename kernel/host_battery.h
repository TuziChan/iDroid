// SPDX-License-Identifier: GPL-3.0-or-later

// The Android battery's latest sample, shared with every guest process through an atomic file.
#pragma once
#include <cstdint>

namespace idroid::host_battery {

enum : int32_t { kUnknown = -1 };

struct Sample {
  int32_t level = kUnknown;          // percent
  int32_t full_charge = kUnknown;    // mAh, derived from Android's charge counter
  int32_t current = kUnknown;        // mA, positive while discharging on Android
  int32_t voltage = kUnknown;        // mV
  int32_t temperature = kUnknown;    // tenths of a degree Celsius
  int32_t status = 0;                // android.os.BatteryManager.BATTERY_STATUS_*
  int32_t present = 0;
  int32_t plugged = 0;               // android.os.BatteryManager.EXTRA_PLUGGED
};

Sample read();

}  // namespace idroid::host_battery
