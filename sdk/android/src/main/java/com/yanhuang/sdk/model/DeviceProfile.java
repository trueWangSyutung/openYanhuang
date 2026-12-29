package com.yanhuang.sdk.model;

import com.yanhuang.sdk.internal.JsonUtils;

import android.content.Context;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.os.Build;
import android.provider.Settings;
import com.yanhuang.sdk.YanHuangException;
import java.util.UUID;

public final class DeviceProfile {
    private final String deviceId;
    private final String manufacturer;
    private final String brand;
    private final String model;
    private final String os;
    private final String osVersion;
    private final String romVersion;
    private final String appVersion;

    private DeviceProfile(Builder builder) {
        this.deviceId = builder.deviceId;
        this.manufacturer = builder.manufacturer;
        this.brand = builder.brand;
        this.model = builder.model;
        this.os = builder.os;
        this.osVersion = builder.osVersion;
        this.romVersion = builder.romVersion;
        this.appVersion = builder.appVersion;
    }

    public static Builder builder(String deviceId) {
        return new Builder(deviceId);
    }

    public static DeviceProfile fromContext(Context context) throws YanHuangException {
        if (context == null) {
            throw YanHuangException.invalidConfiguration("context is required to collect DeviceProfile");
        }
        Context appContext = context.getApplicationContext();
        String deviceId = Settings.Secure.getString(appContext.getContentResolver(), Settings.Secure.ANDROID_ID);
        if (deviceId == null || deviceId.trim().isEmpty()) {
            deviceId = UUID.randomUUID().toString();
        }
        String appVersion = null;
        try {
            PackageInfo packageInfo = appContext.getPackageManager().getPackageInfo(appContext.getPackageName(), 0);
            appVersion = packageInfo.versionName;
        } catch (PackageManager.NameNotFoundException ignored) {
        }
        return builder(deviceId)
            .manufacturer(Build.MANUFACTURER)
            .brand(Build.BRAND)
            .model(Build.MODEL)
            .os("Android")
            .osVersion(Build.VERSION.RELEASE)
            .romVersion(Build.DISPLAY != null ? Build.DISPLAY : Build.VERSION.INCREMENTAL)
            .appVersion(appVersion)
            .build();
    }

    public String getDeviceId() {
        return deviceId;
    }

    public String getManufacturer() {
        return manufacturer;
    }

    public String getBrand() {
        return brand;
    }

    public String getModel() {
        return model;
    }

    public String getOs() {
        return os;
    }

    public String getOsVersion() {
        return osVersion;
    }

    public String getRomVersion() {
        return romVersion;
    }

    public String getAppVersion() {
        return appVersion;
    }

    public static final class Builder {
        private final String deviceId;
        private String manufacturer;
        private String brand;
        private String model;
        private String os;
        private String osVersion;
        private String romVersion;
        private String appVersion;

        private Builder(String deviceId) {
            this.deviceId = deviceId;
        }

        public Builder manufacturer(String manufacturer) {
            this.manufacturer = manufacturer;
            return this;
        }

        public Builder brand(String brand) {
            this.brand = brand;
            return this;
        }

        public Builder model(String model) {
            this.model = model;
            return this;
        }

        public Builder os(String os) {
            this.os = os;
            return this;
        }

        public Builder osVersion(String osVersion) {
            this.osVersion = osVersion;
            return this;
        }

        public Builder romVersion(String romVersion) {
            this.romVersion = romVersion;
            return this;
        }

        public Builder appVersion(String appVersion) {
            this.appVersion = appVersion;
            return this;
        }

        public DeviceProfile build() {
            return new DeviceProfile(this);
        }
    }
}
