// SPDX-License-Identifier: GPL-3.0-or-later

#include "host_battery.h"

#include <fcntl.h>
#include <unistd.h>

#include <cerrno>
#include <cstdio>
#include <cstring>

#include "path.h"

namespace idroid::host_battery {

Sample read() {
  char name[path::kMax];
  snprintf(name, sizeof name, "%s/../host/battery.bin", path::root());
  Sample s;
  int fd = open(name, O_RDONLY | O_CLOEXEC);
  if (fd < 0) return {};
  ssize_t n;
  do n = ::read(fd, &s, sizeof s);
  while (n < 0 && errno == EINTR);
  close(fd);
  if (n != sizeof s || s.level < kUnknown || s.level > 100 || s.status < 0 || s.status > 5) return {};
  return s;
}

}  // namespace idroid::host_battery
