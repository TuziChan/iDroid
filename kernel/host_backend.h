// SPDX-License-Identifier: GPL-3.0-or-later

// Host-side I/O backends. These are narrow, static interfaces: no guest trap or Mach IPC
// hot path crosses a plugin/RPC boundary. The Android loopback implementation is the default;
// another backend can provide the same panel, input and speaker operations without changing
// the Darwin core or the guest device profile.
#pragma once

#include "hostlink.h"

namespace idroid::host {

struct Backend {
  const char* name;
  void (*start)();
  void (*set_input_sink)(hostlink::InputSink sink);
  void (*power)(bool on);
  void (*set_scanout)(bool (*lock)(hostlink::Picture*), void (*unlock)());
  void (*changed)(bool shown_by_host);
  int (*audio_open)(bool cloexec);
};

// Selects a built-in backend before the first guest starts. The current release includes
// android-loopback; the function returns false for an unknown name instead of silently using
// another device's I/O path.
bool select_backend(const char* name);
const Backend& active_backend();
extern const Backend android_loopback_backend;

// Installs a statically linked backend (its storage must outlive the guest). Intended for a
// host port's startup code, not for loading untrusted code into an app process.
void install_backend(const Backend& backend);

}  // namespace idroid::host
