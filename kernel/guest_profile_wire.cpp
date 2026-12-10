// SPDX-License-Identifier: GPL-3.0-or-later

// The target profile's portable, read-only wire parser. No Android or Darwin headers are
// needed here, so host CI can validate exactly the bytes ikernel will consume.
#include "guest_profile.h"

#include <cstring>
#include <memory>

namespace idroid::profile {

const Data* g = nullptr;
static std::unique_ptr<uint8_t[]> bytes;

const char* parse(const void* data, size_t size) {
  if (!data || size < sizeof(Data) || size > sizeof(Data) + (256 << 10)) return "invalid profile size";
  const auto* p = static_cast<const Data*>(data);
  if (p->magic != kMagic || p->version != kVersion || p->header_size != sizeof(Data) ||
      p->total_size != size || p->string_count != kStringCount || p->patch_count > kMaxPatches ||
      p->apfs_volume_count > 16)
    return "unsupported or malformed profile header";
  const auto* raw = static_cast<const uint8_t*>(data);
  for (uint32_t i = 0; i < kStringCount; ++i) {
    if (p->strings[i] >= size - sizeof(Data) ||
        !memchr(raw + sizeof(Data) + p->strings[i], 0, size - sizeof(Data) - p->strings[i]))
      return "profile string is outside the string pool or unterminated";
  }
  for (uint32_t i = 0; i < p->patch_count; ++i) {
    const auto& patch = p->patches[i];
    if (!patch.word_count || patch.word_count > kMaxPatchWords || (patch.address & 3) ||
        (patch.flags & ~kPatchGpuRestore))
      return "invalid target code patch";
  }
  if (p->page_size != 16384 || p->dyld_header_version != 1378 || p->dynamic_region_version != 3)
    return "unsupported VM or dyld ABI";
  const char* personality = reinterpret_cast<const char*>(raw + sizeof(Data) + p->strings[kPersonality]);
  if (strcmp(personality, "ios27-arm64e") != 0 && strcmp(personality, "ipados27-arm64e") != 0)
    return "unsupported guest OS personality";
  const char* layout = reinterpret_cast<const char*>(raw + sizeof(Data) + p->strings[kIoKitLayout]);
  if (strcmp(layout, "ios27-iphone-v1") != 0) return "unsupported IOKit/IOSurface layout";
  bytes = std::make_unique<uint8_t[]>(size);
  memcpy(bytes.get(), raw, size);
  g = reinterpret_cast<const Data*>(bytes.get());
  return nullptr;
}

const char* str(String which) {
  if (!g || which >= kStringCount) return "";
  return reinterpret_cast<const char*>(bytes.get() + sizeof(Data) + g->strings[which]);
}

bool has(Capability capability) { return g && (g->capabilities & capability); }

}  // namespace idroid::profile
