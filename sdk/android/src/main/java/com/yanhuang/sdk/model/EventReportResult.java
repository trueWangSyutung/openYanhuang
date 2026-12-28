package com.yanhuang.sdk.model;

import com.yanhuang.sdk.internal.JsonUtils;
import com.yanhuang.sdk.YanHuangException;

import org.json.JSONObject;

public final class EventReportResult {
    private final int accepted;
    private final int duplicate;

    EventReportResult(JSONObject json) {
        this.accepted = json.optInt("accepted", 0);
        this.duplicate = json.optInt("duplicate", 0);
    }

    public int getAccepted() {
        return accepted;
    }

    public int getDuplicate() {
        return duplicate;
    }

    public static EventReportResult fromJson(JSONObject json) throws YanHuangException {
        try {
            return new EventReportResult(json);
        } catch (Exception e) {
            throw YanHuangException.decoding(JsonUtils.nonNullMessage(e));
        }
    }
}
