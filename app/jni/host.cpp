// SPDX-License-Identifier: GPL-3.0-or-later

// The app's native host capability report. The CPU feature decision is shared with ikernel;
// Java supplies only the Android API level and presentation of the result.
#include <jni.h>
#include <unistd.h>
#include <cstring>

#include "../../kernel/host_capabilities.h"

extern "C" JNIEXPORT jstring JNICALL
Java_dev_idroid_panel_HostCapabilities_nativeMissingCpu(JNIEnv* env, jclass) {
  const auto c = idroid::host::probe();
  return env->NewStringUTF(idroid::host::has_arm64_baseline(c) ? "" : "atomics");
}

extern "C" JNIEXPORT jstring JNICALL
Java_dev_idroid_panel_HostCapabilities_nativeReport(JNIEnv* env, jclass, jint android_api) {
  const auto c = idroid::host::probe();
  char text[512], emulated[80] = {};
  const struct { const char* name; unsigned long bit; } optional[] = {
      {"lrcpc", HWCAP_LRCPC}, {"jscvt", HWCAP_JSCVT}, {"paca", HWCAP_PACA}, {"pacg", HWCAP_PACG}};
  for (const auto& feature : optional) {
    if (c.hwcap & feature.bit) continue;
    if (emulated[0]) strncat(emulated, ", ", sizeof emulated - strlen(emulated) - 1);
    strncat(emulated, feature.name, sizeof emulated - strlen(emulated) - 1);
  }
  snprintf(text, sizeof text,
           "backend=android-loopback;abi=android-linux-arm64;page_size=%d;processors=%d;hwcap=%#lx;hwcap2=%#lx;"
           "kernel=%d.%d;arm64_baseline=%d;linux_abi=%d;zero_copy_display=%d;audio_track=1;"
           "missing_required=%s;emulated=%s;pauth=%d",
           c.page_size, c.processors, c.hwcap, c.hwcap2, c.kernel_major, c.kernel_minor,
           idroid::host::has_arm64_baseline(c), idroid::host::has_linux_abi(c), android_api >= 29,
           idroid::host::has_arm64_baseline(c) ? "" : "atomics", emulated, idroid::host::has_pauth(c));
  return env->NewStringUTF(text);
}
