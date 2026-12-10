// SPDX-License-Identifier: GPL-3.0-or-later

package dev.idroid.panel;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.os.BatteryManager;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.nio.ByteBuffer;
import java.nio.ByteOrder;

/** The Android battery, sampled through its public API and published to the guest's power service. */
final class HostBattery {
    private static final int UNKNOWN = -1;
    private static Context app;
    private static boolean registered;
    private static volatile int level = UNKNOWN, current = UNKNOWN, fullCharge = UNKNOWN;
    private static volatile int voltage = UNKNOWN, temperature = UNKNOWN;
    private static volatile int status = BatteryManager.BATTERY_STATUS_UNKNOWN;
    private static volatile boolean present;
    private static volatile int plugged;

    private HostBattery() { }

    static synchronized void start(Context c) {
        if (app != null) return;
        app = c.getApplicationContext();
        update(app.registerReceiver(null, new IntentFilter(Intent.ACTION_BATTERY_CHANGED)));
        IntentFilter filter = new IntentFilter();
        filter.addAction(Intent.ACTION_BATTERY_CHANGED);
        filter.addAction(Intent.ACTION_TIME_CHANGED);
        filter.addAction(Intent.ACTION_TIMEZONE_CHANGED);
        BroadcastReceiver receiver = new BroadcastReceiver() {
            @Override public void onReceive(Context context, Intent intent) {
                if (Intent.ACTION_BATTERY_CHANGED.equals(intent.getAction())) update(intent);
                else GuestFiles.syncTimeZone(app, new java.io.File(app.getFilesDir(), "root"));
            }
        };
        if (android.os.Build.VERSION.SDK_INT >= 33)
            app.registerReceiver(receiver, filter, Context.RECEIVER_NOT_EXPORTED);
        else app.registerReceiver(receiver, filter);
        registered = true;
    }

    private static void update(Intent battery) {
        if (battery == null) return;
        level = battery.getIntExtra(BatteryManager.EXTRA_LEVEL, UNKNOWN);
        int scale = battery.getIntExtra(BatteryManager.EXTRA_SCALE, 100);
        if (level >= 0 && scale > 0) level = Math.min(100, Math.round(level * 100f / scale));
        else level = UNKNOWN;
        status = battery.getIntExtra(BatteryManager.EXTRA_STATUS, BatteryManager.BATTERY_STATUS_UNKNOWN);
        present = battery.getBooleanExtra(BatteryManager.EXTRA_PRESENT, true);
        plugged = battery.getIntExtra(BatteryManager.EXTRA_PLUGGED, 0);
        voltage = battery.getIntExtra(BatteryManager.EXTRA_VOLTAGE, UNKNOWN);
        temperature = battery.getIntExtra(BatteryManager.EXTRA_TEMPERATURE, UNKNOWN);
        BatteryManager manager = (BatteryManager) app.getSystemService(Context.BATTERY_SERVICE);
        if (manager != null) {
            long charge = manager.getLongProperty(BatteryManager.BATTERY_PROPERTY_CHARGE_COUNTER);
            fullCharge = level > 0 && charge > 0 ? (int) Math.min(Integer.MAX_VALUE,
                    charge * 100 / level / 1000) : UNKNOWN;
            long amps = manager.getLongProperty(BatteryManager.BATTERY_PROPERTY_CURRENT_NOW);
            current = amps == Long.MIN_VALUE ? UNKNOWN : (int) Math.max(Integer.MIN_VALUE,
                    Math.min(Integer.MAX_VALUE, amps / 1000));
        }
        publish();
    }

    private static void publish() {
        File dir = new File(app.getFilesDir(), "host");
        File fresh = new File(dir, "battery.new");
        ByteBuffer data = ByteBuffer.allocate(32).order(ByteOrder.LITTLE_ENDIAN);
        data.putInt(level).putInt(fullCharge).putInt(current).putInt(voltage)
                .putInt(temperature).putInt(status).putInt(present ? 1 : 0).putInt(plugged);
        try {
            if (!dir.isDirectory() && !dir.mkdirs()) throw new IOException("no " + dir);
            try (FileOutputStream out = new FileOutputStream(fresh)) {
                out.write(data.array());
                out.getFD().sync();
            }
            if (!fresh.renameTo(new File(dir, "battery.bin"))) throw new IOException("cannot replace battery.bin");
        } catch (IOException e) {
            fresh.delete();
        }
    }

    static int level() { return level; }
    static boolean registered() { return registered; }
}
