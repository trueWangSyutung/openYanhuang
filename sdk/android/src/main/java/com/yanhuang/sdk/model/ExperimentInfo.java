package com.yanhuang.sdk.model;

import com.yanhuang.sdk.internal.JsonUtils;

import org.json.JSONException;
import org.json.JSONObject;

public final class ExperimentInfo {
    private final String id;
    private final String variantId;

    public ExperimentInfo(String id, String variantId) {
        this.id = id;
        this.variantId = variantId;
    }

    public static ExperimentInfo fromJson(JSONObject json) throws JSONException {
        return new ExperimentInfo(json.getString("id"), json.getString("variant_id"));
    }

    public String getId() {
        return id;
    }

    public String getVariantId() {
        return variantId;
    }
}
