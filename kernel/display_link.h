// SPDX-License-Identifier: GPL-3.0-or-later

// The display link: the panel's pictures as the buffers the GPU drew them into, handed to the
// program that shows them with no copy. The GPU's host process draws each presented frame into
// an AHardwareBuffer (a Vulkan swapchain image) and sends the buffer's handle; the Android app
// gives it to SurfaceFlinger as its panel layer's buffer and says when it is off the screen, so
// the swapchain takes it back.
//
// A SOCK_SEQPACKET unix socket the app listens on, in the abstract namespace (IDROID_DISPLAY_LINK_NAME):
// one message a packet, 32-bit little-endian words. An app and a host of different users (a
// host run from adb's shell) cannot connect to each other; then a relay of the app's user
// carries the packets and their file descriptors between them (tools/display-relay.c).
//
// Host to app:
//   a buffer:  'IDBF', id low, id high, width, height. The next packet is the buffer's handle,
//              as AHardwareBuffer_sendHandleToUnixSocket writes it. Sent once a buffer, before
//              its first frame.
//   a frame:   'IDFR', id low, id high, sequence, fence. The buffer `id` holds the panel's
//              picture; with fence 1 the packet carries one file descriptor, a sync fence that
//              signals once the GPU has finished drawing it.
// App to host:
//   released:  'IDRL', sequence. The frame is off the screen (or was never shown): the host may
//              draw into its buffer again.
//   showing:   'IDSH', 1 or 0. Whether the app has a surface to show frames on: sent as the
//              link begins and at each change. While it has none the host sends no frame.
//
// Plain C, so the app's native side, the relay and the host all include it.
#pragma once
#include <stdint.h>

#define IDROID_DISPLAY_LINK_NAME "idroid-display"
#define IDROID_DISPLAY_ABI_VERSION 1
#define IDROID_DISPLAY_FEATURE_FENCES (1u << 0)
#define IDROID_DISPLAY_FEATURE_RELEASE (1u << 1)

enum {
  kDisplayHello = 0x4c484449,     // 'IDHL'
  kDisplayBuffer = 0x46424449,    // 'IDBF'
  kDisplayFrame = 0x52464449,     // 'IDFR'
  kDisplayReleased = 0x4c524449,  // 'IDRL'
  kDisplayShowing = 0x48534449,   // 'IDSH'
};

struct DisplayPacket {
  uint32_t magic;
  uint16_t abi_version;
  uint16_t header_size;
  uint32_t flags;
  uint32_t a, b, c, d;  // as the message's kind says, in its order
};

static inline int idroid_display_compatible(const struct DisplayPacket* p) {
  return p->abi_version == IDROID_DISPLAY_ABI_VERSION &&
         p->header_size == sizeof(struct DisplayPacket);
}

#define IDROID_DISPLAY_PACKET(kind, flags_, a_, b_, c_, d_) \
  { (kind), IDROID_DISPLAY_ABI_VERSION, sizeof(struct DisplayPacket), (flags_), (a_), (b_), (c_), (d_) }
