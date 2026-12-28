package com.yanhuang.sdk.model;

import com.yanhuang.sdk.internal.JsonUtils;
import com.yanhuang.sdk.YanHuangException;

import org.json.JSONObject;

public final class DeviceResponse {
    private final String id;
    private final String projectId;
    private final String environment;
    private final String deviceId;
    private final String appId;
    private final String brand;
    private final String model;
    private final String os;
    private final String osVersion;
    private final String appVersion;
    private final String status;
    private final boolean consentGranted;
    private final String firstSeenAt;
    private final String lastSeenAt;
    private final long eventCount;
    private final boolean online;

    DeviceResponse(JSONObject json) {
        this.id = JsonUtils.optNullableString(json, "id");
        this.projectId = JsonUtils.optNullableString(json, "project_id");
        this.environment = JsonUtils.optNullableString(json, "environment");
        this.deviceId = JsonUtils.optNullableString(json, "device_id");
        this.appId = JsonUtils.optNullableString(json, "app_id");
        this.brand = JsonUtils.optNullableString(json, "brand");
        this.model = JsonUtils.optNullableString(json, "model");
        this.os = JsonUtils.optNullableString(json, "os");
        this.osVersion = JsonUtils.optNullableString(json, "os_version");
        this.appVersion = JsonUtils.optNullableString(json, "app_version");
        this.status = JsonUtils.optNullableString(json, "status");
        this.consentGranted = json.optBoolean("consent_granted", false);
        this.firstSeenAt = JsonUtils.optNullableString(json, "first_seen_at");
        this.lastSeenAt = JsonUtils.optNullableString(json, "last_seen_at");
        this.eventCount = json.optLong("event_count", 0L);
        this.online = json.optBoolean("online", false);
    }

    public String getId() {
        return id;
    }

    public String getProjectId() {
        return projectId;
    }

    public String getEnvironment() {
        return environment;
    }

    public String getDeviceId() {
        return deviceId;
    }

    public String getAppId() {
        return appId;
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

    public String getStatus() {
        return status;
    }

    public boolean isConsentGranted() {
        return consentGranted;
    }

    public String getFirstSeenAt() {
        return firstSeenAt;
    }

    public String getLastSeenAt() {
        return lastSeenAt;
    }

    public long getEventCount() {
        return eventCount;
    }

    public boolean isOnline() {
        return online;
    }

    public static DeviceResponse fromJson(JSONObject json) throws YanHuangException {
        try {
            return new DeviceResponse(json);
        } catch (Exception e) {
            throw YanHuangException.decoding(JsonUtils.nonNullMessage(e));
        }
    }
}
