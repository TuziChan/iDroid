// SPDX-License-Identifier: GPL-3.0-or-later

// The device and firmware personality prepared by fwprep from firmware/targets/*.json.
// The file is read-only after its atomic installation and inherited by every guest process.
#pragma once
#include <cstdint>
#include <cstddef>

namespace idroid::profile {

inline constexpr char kRelativePath[] = "System/Library/Caches/idroid/guest-profile.bin";
inline constexpr uint32_t kMagic = 0x50504749;  // 'IGPP', little endian
inline constexpr uint32_t kVersion = 1;
inline constexpr uint32_t kMaxPatches = 16;
inline constexpr uint32_t kMaxPatchWords = 8;

enum String : uint32_t {
  kId,
  kPersonality,
  kOsVersion,
  kOsBuild,
  kDarwinRelease,
  kDarwinVersion,
  kHostname,
  kReleaseType,
  kBootProgram,
  kDyldPath,
  kCryptexRoot,
  kCryptexCachePath,
  kCacheBasename,
  kProduct,
  kName,
  kBoard,
  kTargetType,
  kJetsamProductType,
  kKernelUuid,
  kBootSessionUuid,
  kCachePatchSet,
  kIoKitLayout,
  kStringCount
};

#pragma pack(push, 4)
struct CodePatch {
  uint64_t address;
  uint32_t word_count;
  uint32_t flags;  // kPatchGpuRestore: undo the software fallback for a GPU host
  uint32_t expect[kMaxPatchWords];
  uint32_t words[kMaxPatchWords];
  uint32_t restore[kMaxPatchWords];
};

struct Data {
  uint32_t magic;
  uint16_t version;
  uint16_t header_size;
  uint32_t total_size;
  uint32_t string_count;
  uint32_t patch_count;
  uint32_t os_revision;
  uint32_t cpu_type;
  uint32_t cpu_subtype;
  uint32_t cpu_family;
  uint32_t cpu_subfamily;
  uint32_t page_size;
  uint32_t cache_line_size;
  uint32_t l1_instruction_cache;
  uint32_t l1_data_cache;
  uint32_t l2_cache;
  uint32_t panel_width;
  uint32_t panel_height;
  uint32_t panel_ppi;
  uint32_t panel_scale;
  uint32_t chip_id;
  uint32_t board_id;
  uint32_t capabilities;
  uint32_t dyld_header_version;
  uint32_t dynamic_region_version;
  uint32_t apfs_volume_count;
  uint32_t reserved[5];
  uint8_t cache_uuid[16];
  uint32_t apfs_volume_roles[16];
  uint32_t strings[kStringCount];
  CodePatch patches[kMaxPatches];
};
#pragma pack(pop)
static_assert(sizeof(CodePatch) == 112, "profile patch ABI");
static_assert(sizeof(Data) == 2080, "profile header ABI");

inline constexpr uint32_t kPatchGpuRestore = 1;

enum Capability : uint32_t {
  kWifi = 1u << 0,
  kCellular = 1u << 1,
  kSep = 1u << 2,
  kExtendedApfs = 1u << 3,
  kXart = 1u << 4,
  kTouchscreen = 1u << 5,
  kButtons = 1u << 6,
  kSpeaker = 1u << 7,
};

extern const Data* g;

// Loads the profile beside registry.bin. A malformed or unknown profile is fatal: booting
// with another target's identity or patches is worse than refusing the firmware.
void load();
// Validates and adopts a complete profile. Returns null on success, otherwise a static
// description of the first invalid field; no process termination, for native unit tests.
const char* parse(const void* data, size_t size);
const char* str(String which);
bool has(Capability capability);

}  // namespace idroid::profile
