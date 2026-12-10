// SPDX-License-Identifier: GPL-3.0-or-later

// Runtime capabilities of the Android/Linux host. These describe what the host offers,
// not what the selected virtual iPhone/iPad claims in sysctl.
#pragma once
#include <sys/auxv.h>
#include <sys/utsname.h>
#include <asm/hwcap.h>
#include <cstdio>
#include <unistd.h>

namespace idroid::host {

struct Capabilities {
  unsigned long hwcap = 0, hwcap2 = 0;
  int kernel_major = 0, kernel_minor = 0;
  int page_size = 0;
  int processors = 0;
};

inline Capabilities probe() {
  Capabilities c;
  c.hwcap = getauxval(AT_HWCAP);
  c.hwcap2 = getauxval(AT_HWCAP2);
  utsname u{};
  if (uname(&u) == 0) sscanf(u.release, "%d.%d", &c.kernel_major, &c.kernel_minor);
  c.page_size = static_cast<int>(sysconf(_SC_PAGESIZE));
  c.processors = static_cast<int>(sysconf(_SC_NPROCESSORS_CONF));
  return c;
}

inline bool has_arm64_baseline(const Capabilities& c) {
  // LSE is the only unconditional instruction requirement. RCpc, JSCVT and PAuth have
  // cache-rewrite/software fallbacks (isa_compat.cpp and fwprep's HostOptions).
  return (c.hwcap & HWCAP_ATOMICS) != 0;
}

inline bool has_pauth(const Capabilities& c) { return (c.hwcap & HWCAP_PACA) != 0; }

inline bool has_linux_abi(const Capabilities& c) {
  const int minor = has_pauth(c) ? 13 : 10;
  return c.kernel_major > 5 || (c.kernel_major == 5 && c.kernel_minor >= minor);
}

}  // namespace idroid::host
