// SPDX-License-Identifier: GPL-3.0-or-later

// Host-native test of the exact profile wire parser used by ikernel, plus both link headers.
#include <cstdio>
#include <cstdlib>
#include <fstream>
#include <iterator>
#include <string>
#include <vector>

#include "display_link.h"
#include "gpu_link.h"
#include "guest_profile.h"

namespace {
int checks;
void expect(bool condition, const char* what) {
  ++checks;
  if (!condition) {
    std::fprintf(stderr, "FAILED %s\n", what);
    std::exit(1);
  }
}
}

int main(int argc, char** argv) {
  if (argc != 2 && argc != 3) {
    std::fprintf(stderr, "usage: wiretest guest-profile.bin [ipad-profile.bin]\n");
    return 2;
  }
  std::ifstream in(argv[1], std::ios::binary);
  std::vector<uint8_t> bytes((std::istreambuf_iterator<char>(in)), std::istreambuf_iterator<char>());
  expect(!bytes.empty(), "profile file is readable");
  expect(idroid::profile::parse(bytes.data(), bytes.size()) == nullptr, "Go profile parses in native C++");
  using namespace idroid;
  expect(profile::g->header_size == sizeof(profile::Data), "profile header size");
  expect(profile::str(profile::kProduct)[0] != 0, "product string");
  expect(profile::str(profile::kCacheBasename)[0] != 0, "cache basename");
  expect(profile::g->patch_count > 0, "guarded patches are present");

  std::vector<uint8_t> bad = bytes;
  bad[4] = 0xff;
  expect(profile::parse(bad.data(), bad.size()) != nullptr, "unknown profile version is rejected");
  bad = bytes;
  bad.resize(32);
  expect(profile::parse(bad.data(), bad.size()) != nullptr, "truncated profile is rejected");
  bad = bytes;
  bad[6] = 0;
  bad[7] = 0;
  expect(profile::parse(bad.data(), bad.size()) != nullptr, "wrong header length is rejected");
  expect(profile::str(profile::kProduct)[0] != 0, "failed parse preserves the last valid profile");

  gpulink::Request rq{};
  rq.magic = gpulink::kMagic;
  rq.abi_version = gpulink::kAbiVersion;
  rq.header_size = sizeof rq;
  expect(gpulink::compatible(rq), "GPU request version");
  rq.header_size--;
  expect(!gpulink::compatible(rq), "GPU request size rejection");
  gpulink::Reply rp{};
  rp.abi_version = gpulink::kAbiVersion;
  rp.header_size = sizeof rp;
  expect(gpulink::compatible(rp), "GPU reply version");

  DisplayPacket display = IDROID_DISPLAY_PACKET(kDisplayHello, IDROID_DISPLAY_FEATURE_FENCES, 0, 0, 0, 0);
  expect(idroid_display_compatible(&display), "display hello version");
  display.header_size = 20;
  expect(!idroid_display_compatible(&display), "old display packet rejection");

  std::printf("ok wire/profile: %d checks, target %s, %ux%u\n", checks,
              profile::str(profile::kId), profile::g->panel_width, profile::g->panel_height);
  if (argc == 3) {
    std::ifstream other(argv[2], std::ios::binary);
    std::vector<uint8_t> ipad((std::istreambuf_iterator<char>(other)), std::istreambuf_iterator<char>());
    expect(profile::parse(ipad.data(), ipad.size()) == nullptr, "second iPadOS profile parses");
    expect(std::string(profile::str(profile::kPersonality)) == "ipados27-arm64e", "iPadOS personality");
    expect(std::string(profile::str(profile::kProduct)) == "iPadTest,1", "second target product");
    expect(profile::g->panel_width == 1668 && profile::g->panel_height == 2388 &&
               profile::g->panel_ppi == 265 && profile::g->panel_scale == 2,
           "second target panel is injected");
    std::printf("ok wire/profile: second target %s, %ux%u@%ux\n", profile::str(profile::kId),
                profile::g->panel_width, profile::g->panel_height, profile::g->panel_scale);
  }
  return 0;
}
