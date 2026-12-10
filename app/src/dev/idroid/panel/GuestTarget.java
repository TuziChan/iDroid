// SPDX-License-Identifier: GPL-3.0-or-later

package dev.idroid.panel;

import android.content.Context;

import org.json.JSONException;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.Iterator;
import java.util.List;
import java.util.Set;

/** The firmware/device description shared with fwprep and ikernel. */
final class GuestTarget {
    static final String DEFAULT_ASSET = "firmware/targets/ios27-24b156-iphone14,7.json";
    private static final String OVERRIDE = "target.json";

    static final class Member {
        final String role, path;
        final long compressedSize;

        Member(JSONObject o) throws JSONException {
            role = o.getString("role");
            path = o.getString("path");
            compressedSize = o.getLong("compressedSize");
        }
    }

    final String id, version, build, product, name, bootProgram, cacheUuid, launchdJobCache;
    final int panelWidth, panelHeight, panelPpi, panelScale;
    final String archiveUrl;
    final long archiveSize;
    final List<Member> members = new ArrayList<>();
    final JSONObject installWeights;
    private final String json;

    private GuestTarget(String text) throws JSONException {
        json = text;
        JSONObject root = new JSONObject(text);
        if (root.getInt("schemaVersion") != 1) throw new JSONException("unsupported target schema");
        id = root.getString("id");
        JSONObject os = root.getJSONObject("os"), device = root.getJSONObject("device");
        String personality = os.getString("personality");
        if (!personality.equals("ios27-arm64e") && !personality.equals("ipados27-arm64e"))
            throw new JSONException("unsupported personality " + personality);
        JSONObject abi = root.getJSONObject("abi");
        if (abi.getInt("dyldHeaderVersion") != 1378)
            throw new JSONException("unsupported dyld ABI");
        if (!abi.getString("ioKitLayout").equals("ios27-iphone-v1"))
            throw new JSONException("unsupported IOKit layout");
        version = os.getString("version");
        build = os.getString("build");
        bootProgram = os.getString("bootProgram");
        launchdJobCache = os.getString("launchdJobCache");
        product = device.getString("product");
        name = device.getString("name");
        JSONObject panel = device.getJSONObject("panel");
        panelWidth = panel.getInt("width");
        panelHeight = panel.getInt("height");
        panelPpi = panel.getInt("ppi");
        panelScale = panel.getInt("scale");
        cacheUuid = root.getJSONObject("abi").getString("cacheUuid");
        JSONObject archive = root.getJSONObject("archive");
        archiveUrl = archive.getString("url");
        archiveSize = archive.getLong("size");
        org.json.JSONArray all = archive.getJSONArray("members");
        Set<String> roles = new HashSet<>(), names = new HashSet<>();
        for (int i = 0; i < all.length(); i++) {
            Member member = new Member(all.getJSONObject(i));
            if (!roles.add(member.role) || !names.add(memberName(member)))
                throw new JSONException("duplicate firmware member");
            members.add(member);
        }
        installWeights = root.getJSONObject("installWeights");
        for (String step : new String[] {"system", "cryptex", "cache", "registry", "data"})
            if (installWeights.optLong(step) <= 0) throw new JSONException("missing install weight " + step);
        if (members.size() != 3 || !roles.contains("system") || !roles.contains("cryptex")
                || !roles.contains("deviceTree") || total() <= 0 || cacheUuid.length() != 36)
            throw new JSONException("incomplete firmware target");
    }

    private static GuestTarget current;
    private static float panelAspect = 1170f / 2532f;

    static float panelAspect(Context c) {
        if (current == null) get(c);
        return panelAspect;
    }

    static synchronized GuestTarget get(Context c) {
        File override = new File(Kernel.home(c), OVERRIDE);
        String asset = DEFAULT_ASSET;
        try {
            byte[] bytes;
            if (override.exists()) {
                try (InputStream in = new java.io.FileInputStream(override)) {
                    bytes = readAll(in);
                }
            } else {
                try (InputStream in = c.getAssets().open(asset)) {
                    bytes = readAll(in);
                }
            }
            String text = new String(bytes, StandardCharsets.UTF_8);
            if (current == null || !current.json.equals(text)) {
                current = new GuestTarget(text);
                panelAspect = (float) current.panelWidth / current.panelHeight;
            }
            return current;
        } catch (IOException | JSONException e) {
            throw new IllegalStateException("invalid guest target " + (override.exists() ? override : asset), e);
        }
    }

    void writeManifest(File file) throws IOException {
        writeAtomic(file, json.getBytes(StandardCharsets.UTF_8));
    }

    static void prepareManifest(Context c, File file) throws IOException {
        writeAtomic(file, get(c).json.getBytes(StandardCharsets.UTF_8));
    }

    /** Installs the selected target and regenerates the native profile on every app update. */
    static void prepare(Context c, GuestTarget target, File root) throws IOException, InterruptedException {
        String libs = c.getApplicationInfo().nativeLibraryDir;
        File manifest = new File(Kernel.home(c), "target.active.json");
        target.writeManifest(manifest);
        Process p = new ProcessBuilder(libs + "/libfwprep.so", "profile",
                "-target", manifest.getPath(), "-root", root.getPath())
                .redirectErrorStream(true).start();
        byte[] output;
        try (InputStream in = p.getInputStream()) {
            output = readAll(in);
        }
        if (p.waitFor() != 0)
            throw new IOException("fwprep profile failed: " + new String(output, StandardCharsets.UTF_8));
        // fwprep atomically writes both guest-profile.bin and target.json.
    }

    long total() {
        long total = 0;
        for (Member m : members) total += m.compressedSize;
        return total;
    }

    Member member(String role) {
        for (Member m : members) if (m.role.equals(role)) return m;
        throw new IllegalArgumentException(role);
    }

    String memberName(Member m) {
        return m.path.substring(m.path.lastIndexOf('/') + 1);
    }

    long installTotal() {
        long total = 0;
        for (Iterator<String> it = installWeights.keys(); it.hasNext(); )
            total += installWeights.optLong(it.next());
        return total;
    }

    private static byte[] readAll(InputStream in) throws IOException {
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        byte[] buffer = new byte[16384];
        for (int n; (n = in.read(buffer)) > 0; ) out.write(buffer, 0, n);
        return out.toByteArray();
    }

    private static void writeAtomic(File file, byte[] bytes) throws IOException {
        File fresh = new File(file.getPath() + ".new");
        try (FileOutputStream out = new FileOutputStream(fresh)) {
            out.write(bytes);
            out.getFD().sync();
        }
        if (!fresh.renameTo(file)) {
            fresh.delete();
            throw new IOException("cannot replace " + file);
        }
    }
}
