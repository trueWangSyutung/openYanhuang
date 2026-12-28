package com.yanhuang.sdk;

import java.util.Iterator;
import java.util.LinkedHashMap;
import java.util.Map;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

final class JsonUtils {
    private JsonUtils() {}

    static String optNullableString(JSONObject object, String key) {
        if (object == null || !object.has(key) || object.isNull(key)) {
            return null;
        }
        return object.optString(key, null);
    }

    static Object optValue(JSONObject object, String key) {
        if (object == null || !object.has(key) || object.isNull(key)) {
            return null;
        }
        Object value = object.opt(key);
        return value == JSONObject.NULL ? null : value;
    }

    static Map<String, ConfigValue> parseConfigs(JSONObject data) throws JSONException {
        Map<String, ConfigValue> configs = new LinkedHashMap<>();
        JSONObject configsJson = data.optJSONObject("configs");
        if (configsJson == null) {
            return configs;
        }
        Iterator<String> keys = configsJson.keys();
        while (keys.hasNext()) {
            String key = keys.next();
            Object rawValue = configsJson.get(key);
            if (!(rawValue instanceof JSONObject)) {
                throw new JSONException("invalid config value for " + key);
            }
            configs.put(key, ConfigValue.fromJson((JSONObject) rawValue));
        }
        return configs;
    }

    static String nonNullMessage(Throwable error) {
        String message = error.getMessage();
        return message != null && !message.isEmpty() ? message : error.getClass().getSimpleName();
    }
}
