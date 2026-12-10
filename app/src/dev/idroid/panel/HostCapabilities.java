// SPDX-License-Identifier: GPL-3.0-or-later

package dev.idroid.panel;

import android.os.Build;
import android.util.Log;

import java.util.LinkedHashMap;
import java.util.Map;

/** What Android/Linux can actually provide, independently of the virtual guest device. */
final class HostCapabilities {
    private static final String TAG = "iDroid";
    private static boolean probeFailed;

    static final class Report {
        final Map<String, String> values = new LinkedHashMap<>();

        String get(String name) { return values.get(name); }

        boolean yes(String name) { return "1".equals(get(name)); }

        @Override public String toString() { return values.toString(); }
    }

    private static Report report;

    static synchronized Report get() {
        if (report != null) return report;
        Report r = new Report();
        r.values.put("zero_copy_display", Build.VERSION.SDK_INT >= 29 ? "1" : "0");
        r.values.put("audio_track", "1");
        try {
            DisplayLink.loadNative();
            r.values.put("missing_cpu", nativeMissingCpu());
            String text = nativeReport(Build.VERSION.SDK_INT);
            for (String item : text.split(";")) {
                int at = item.indexOf('=');
                if (at > 0) {
                    String value = item.substring(at + 1);
                    r.values.put(item.substring(0, at), value.isEmpty() ? null : value);
                }
            }
        } catch (Throwable t) {
            probeFailed = true;
            Log.w(TAG, "native host capability probe unavailable", t);
        }
        report = r;
        return r;
    }

    static String missingCpuFeatures() {
        Report r = get();
        if (probeFailed) return null;
        String missing = r.get("missing_cpu");
        return missing == null || missing.isEmpty() ? null : missing;
    }

    private static native String nativeReport(int androidApi);
    private static native String nativeMissingCpu();
}
