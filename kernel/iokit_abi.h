// SPDX-License-Identifier: GPL-3.0-or-later

// Version-sensitive private IOKit structures. A target's abi.ioKitLayout is checked by the
// profile parser before any guest starts; these offsets are never selected by product name.
#pragma once

#include <cstddef>
#include <cstdint>

#include "guest_profile.h"

namespace idroid::iokit_abi {

struct SwapLayout {
  size_t state_size;
  size_t ids;
  size_t layer_count;
  size_t wait_values;
  size_t signal_values;
  size_t wait_ports;
  size_t signal_ports;
  size_t event_slots;
  size_t events_size;
};

inline constexpr SwapLayout kIos27IPhoneV1 = {
    0xac, 0x98, 4, 0x50, 0x78, 0x2a8, 0x2bc, 5, 0x2d0,
};

inline const SwapLayout& swap() {
  // guest_profile_wire.cpp rejects every other layout before this is called.
  return kIos27IPhoneV1;
}

// IOSurfaceRoot's create/lookup reply for the same ABI. Kept beside the swap layout so a
// future adapter changes one contract, not scattered constants in the Mach/IOKit core.
struct SurfaceReplyLayout {
  size_t header_size;
  size_t plane_size;
  size_t id;
  size_t alloc_size;
  size_t width;
  size_t height;
  size_t bytes_per_row;
  size_t pixel_format;
  size_t plane_count;
  size_t bytes_per_element;
  size_t element_size;
  size_t cache_mode;
  size_t trace_id;
};

inline constexpr SurfaceReplyLayout kSurfaceIos27IPhoneV1 = {
    0x88, 0x98, 0x18, 0x20, 0x28, 0x30, 0x38, 0x48, 0x58, 0x60, 0x62, 0x64, 0x78,
};

inline const SurfaceReplyLayout& surface_reply() { return kSurfaceIos27IPhoneV1; }

}  // namespace idroid::iokit_abi
