package com.yanhuang.sdk.model;

import com.yanhuang.sdk.internal.JsonUtils;
import com.yanhuang.sdk.YanHuangException;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

public final class ConfigUpdatedEvent {
    private final String type;
    private final String projectId;
    private final String environment;
    private final String configGroup;
    private final int version;
    private final List<String> changedKeys;
    private final String timestamp;

    public ConfigUpdatedEvent(
        String type,
        String projectId,
        String environment,
        String configGroup,
        int version,
        List<String> changedKeys,
        String timestamp
    ) {
        this.type = type;
        this.projectId = projectId;
        this.environment = environment;
        this.configGroup = configGroup;
        this.version = version;
        this.changedKeys = changedKeys != null
            ? Collections.unmodifiableList(new ArrayList<>(changedKeys))
            : null;
        this.timestamp = timestamp;
    }

    public static ConfigUpdatedEvent fromJson(JSONObject json) throws YanHuangException {
        try {
            String type = json.getString("type");
            String projectId = json.getString("project_id");
            String environment = JsonUtils.optNullableString(json, "environment");
            String configGroup = json.getString("config_group");
            int version = json.getInt("version");
            List<String> changedKeys = null;
            JSONArray changedKeysJson = json.optJSONArray("changed_keys");
            if (changedKeysJson != null) {
                changedKeys = new ArrayList<>(changedKeysJson.length());
                for (int i = 0; i < changedKeysJson.length(); i++) {
                    changedKeys.add(changedKeysJson.getString(i));
                }
            }
            String timestamp = JsonUtils.optNullableString(json, "timestamp");
            return new ConfigUpdatedEvent(
                type,
                projectId,
                environment,
                configGroup,
                version,
                changedKeys,
                timestamp
            );
        } catch (JSONException e) {
            throw YanHuangException.decoding(JsonUtils.nonNullMessage(e));
        }
    }

    public String getType() {
        return type;
    }

    public String getProjectId() {
        return projectId;
    }

    public String getEnvironment() {
        return environment;
    }

    public String getConfigGroup() {
        return configGroup;
    }

    public int getVersion() {
        return version;
    }

    public List<String> getChangedKeys() {
        return changedKeys;
    }

    public String getTimestamp() {
        return timestamp;
    }
}
