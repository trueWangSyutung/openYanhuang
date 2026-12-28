package com.yanhuang.sdk.model;

import com.yanhuang.sdk.internal.JsonUtils;

import org.json.JSONException;
import org.json.JSONObject;

public final class ConfigValue {
    private final String type;
    private final Object value;

    public ConfigValue(String type, Object value) {
        this.type = type;
        this.value = value;
    }

    public static ConfigValue fromJson(JSONObject json) throws JSONException {
        String type = json.optString("type", "");
        Object value = JsonUtils.optValue(json, "value");
        return new ConfigValue(type, value);
    }

    public String getType() {
        return type;
    }

    public Object getValue() {
        return value;
    }

    public String getString(String defaultValue) {
        if (value instanceof String) {
            return (String) value;
        }
        if (value instanceof Number) {
            Number number = (Number) value;
            double doubleValue = number.doubleValue();
            if (!Double.isNaN(doubleValue) && !Double.isInfinite(doubleValue)
                && doubleValue == Math.rint(doubleValue)
                && Math.abs(doubleValue) <= 9_007_199_254_740_992D) {
                return String.valueOf(number.longValue());
            }
            return String.valueOf(number);
        }
        if (value instanceof Boolean) {
            return String.valueOf(value);
        }
        return defaultValue;
    }

    public String getString() {
        return getString("");
    }

    public boolean getBoolean(boolean defaultValue) {
        return value instanceof Boolean ? (Boolean) value : defaultValue;
    }

    public boolean getBoolean() {
        return getBoolean(false);
    }

    public int getInt(int defaultValue) {
        return value instanceof Number ? ((Number) value).intValue() : defaultValue;
    }

    public int getInt() {
        return getInt(0);
    }

    public long getLong(long defaultValue) {
        return value instanceof Number ? ((Number) value).longValue() : defaultValue;
    }

    public double getDouble(double defaultValue) {
        return value instanceof Number ? ((Number) value).doubleValue() : defaultValue;
    }

    public double getDouble() {
        return getDouble(0D);
    }
}
