// SPDX-License-Identifier: GPL-3.0-or-later

#include "guest_profile.h"

#include <fcntl.h>
#include <sys/stat.h>
#include <unistd.h>

#include <cstdlib>
#include <cstring>
#include <vector>

#include "log.h"
#include "path.h"

namespace idroid::profile {

void load() {
  char host[path::kMax];
  char guest[path::kMax];
  snprintf(guest, sizeof guest, "/%s", kRelativePath);
  if (path::resolve(guest, true, host) != 0)
    fatal("guest profile %s: run fwprep profile -target TARGET.json -root ROOT", guest);
  int fd = open(host, O_RDONLY | O_CLOEXEC);
  if (fd < 0) fatal("guest profile %s: %s", host, strerror(errno));
  struct stat st {};
  if (fstat(fd, &st) != 0 || st.st_size < static_cast<off_t>(sizeof(Data)) ||
      st.st_size > static_cast<off_t>(sizeof(Data) + (256 << 10))) {
    close(fd);
    fatal("guest profile %s: invalid size", host);
  }
  std::vector<uint8_t> input(static_cast<size_t>(st.st_size));
  size_t done = 0;
  while (done < input.size()) {
    ssize_t n = read(fd, input.data() + done, input.size() - done);
    if (n <= 0) {
      close(fd);
      fatal("guest profile %s: short read", host);
    }
    done += static_cast<size_t>(n);
  }
  close(fd);
  if (const char* error = parse(input.data(), input.size())) fatal("guest profile %s: %s", host, error);
  ILOG(kLoad, "target %s: %s %s (%s), %s, panel %ux%u@%ux", str(kId), str(kPersonality),
       str(kOsVersion), str(kOsBuild), str(kProduct), g->panel_width, g->panel_height, g->panel_scale);
}

}  // namespace idroid::profile
