package com.yanhuang.sdk.model;

import com.yanhuang.sdk.internal.JsonUtils;

import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.Map;

public final class ConfigSnapshot {
    private final Map<String, ConfigValue> configs;
    private final int version;

    public ConfigSnapshot(Map<String, ConfigValue> configs, int version) {
        this.configs = Collections.unmodifiableMap(new LinkedHashMap<>(configs));
        this.version = version;
    }

    public Map<String, ConfigValue> getConfigs() {
        return configs;
    }

    public int getVersion() {
        return version;
    }

    public ConfigValue get(String key) {
        return configs.get(key);
    }

    public String getString(String key, String defaultValue) {
        ConfigValue configValue = configs.get(key);
        return configValue != null ? configValue.getString(defaultValue) : defaultValue;
    }

    public String getString(String key) {
        return getString(key, "");
    }

    public boolean getBoolean(String key, boolean defaultValue) {
        ConfigValue configValue = configs.get(key);
        return configValue != null ? configValue.getBoolean(defaultValue) : defaultValue;
    }

    public boolean getBoolean(String key) {
        return getBoolean(key, false);
    }

    public int getInt(String key, int defaultValue) {
        ConfigValue configValue = configs.get(key);
        return configValue != null ? configValue.getInt(defaultValue) : defaultValue;
    }

    public int getInt(String key) {
        return getInt(key, 0);
    }

    public double getDouble(String key, double defaultValue) {
        ConfigValue configValue = configs.get(key);
        return configValue != null ? configValue.getDouble(defaultValue) : defaultValue;
    }

    public double getDouble(String key) {
        return getDouble(key, 0D);
    }
}
