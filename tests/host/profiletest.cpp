// SPDX-License-Identifier: GPL-3.0-or-later

// Native, device-side tests of the target profile parser and the two wire headers.
#include <cstdio>
#include <cstdlib>
#include <cstring>

#include "display_link.h"
#include "gpu_link.h"
#include "guest_profile.h"
#include "log.h"
#include "path.h"

namespace {
int checks;

void expect(bool condition, const char* what) {
  ++checks;
  if (!condition) {
    fprintf(stderr, "FAILED %s\n", what);
    exit(1);
  }
}
}  // namespace

int main(int argc, char** argv) {
  if (argc != 2) {
    fprintf(stderr, "usage: profiletest ROOT\n");
    return 2;
  }
  idroid::path::set_root(argv[1]);
  idroid::profile::load();
  using namespace idroid;
  expect(profile::g->magic == profile::kMagic, "profile magic");
  expect(profile::g->header_size == sizeof(profile::Data), "profile header matches C++");
  expect(profile::g->patch_count <= profile::kMaxPatches, "patch table bounds");
  expect(profile::g->page_size == 16384, "current VM page ABI");
  expect(profile::g->panel_width > 0 && profile::g->panel_height > 0 && profile::g->panel_ppi > 0,
         "complete panel");
  expect(profile::str(profile::kProduct)[0] != 0, "product string");
  expect(profile::str(profile::kCacheBasename)[0] != 0, "cache basename");
  expect(profile::str(profile::kBootProgram)[0] == '/', "absolute boot program");
  expect(profile::str(profile::kCryptexCachePath)[0] == '/', "absolute cache directory");

  gpulink::Request request{};
  request.magic = gpulink::kMagic;
  request.abi_version = gpulink::kAbiVersion;
  request.header_size = sizeof request;
  expect(gpulink::compatible(request), "GPU request negotiation");
  request.abi_version++;
  expect(!gpulink::compatible(request), "GPU request version rejection");
  request.abi_version = gpulink::kAbiVersion;
  request.header_size--;
  expect(!gpulink::compatible(request), "GPU request size rejection");

  gpulink::Reply reply{};
  reply.abi_version = gpulink::kAbiVersion;
  reply.header_size = sizeof reply;
  expect(gpulink::compatible(reply), "GPU reply negotiation");
  reply.header_size = 0;
  expect(!gpulink::compatible(reply), "GPU reply size rejection");

  DisplayPacket display = IDROID_DISPLAY_PACKET(kDisplayHello, IDROID_DISPLAY_FEATURE_FENCES, 0, 0, 0, 0);
  expect(display.header_size == sizeof display, "display packet size");
  expect(idroid_display_compatible(&display), "display negotiation");
  display.abi_version++;
  expect(!idroid_display_compatible(&display), "display version rejection");
  display.abi_version = IDROID_DISPLAY_ABI_VERSION;
  display.header_size = 20;  // the old, unversioned header's size
  expect(!idroid_display_compatible(&display), "old display header rejection");

  printf("ok profile/protocol: %d checks, target %s, panel %ux%u\n", checks,
         profile::str(profile::kId), profile::g->panel_width, profile::g->panel_height);
  return 0;
}
