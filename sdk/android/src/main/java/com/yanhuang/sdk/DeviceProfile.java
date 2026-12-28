package com.yanhuang.sdk;

public final class DeviceProfile {
    private final String deviceId;
    private final String brand;
    private final String model;
    private final String os;
    private final String osVersion;
    private final String appVersion;

    private DeviceProfile(Builder builder) {
        this.deviceId = builder.deviceId;
        this.brand = builder.brand;
        this.model = builder.model;
        this.os = builder.os;
        this.osVersion = builder.osVersion;
        this.appVersion = builder.appVersion;
    }

    public static Builder builder(String deviceId) {
        return new Builder(deviceId);
    }

    public String getDeviceId() {
        return deviceId;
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

    public String getAppVersion() {
        return appVersion;
    }

    public static final class Builder {
        private final String deviceId;
        private String brand;
        private String model;
        private String os;
        private String osVersion;
        private String appVersion;

        private Builder(String deviceId) {
            this.deviceId = deviceId;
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

        public Builder appVersion(String appVersion) {
            this.appVersion = appVersion;
            return this;
        }

        public DeviceProfile build() {
            return new DeviceProfile(this);
        }
    }
}
