// SPDX-License-Identifier: GPL-3.0-or-later

#include "host_backend.h"

#include <cstring>

#include "log.h"

namespace idroid::host {
namespace {
const Backend* active = nullptr;
}

void install_backend(const Backend& backend) {
  active = &backend;
}

const Backend& active_backend() {
  if (!active) fatal("no host backend selected");
  return *active;
}

bool select_backend(const char* name) {
  if (strcmp(name, android_loopback_backend.name) == 0) {
    install_backend(android_loopback_backend);
    return true;
  }
  return false;
}

}  // namespace idroid::host
