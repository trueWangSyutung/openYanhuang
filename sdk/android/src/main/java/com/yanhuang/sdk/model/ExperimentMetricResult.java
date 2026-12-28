package com.yanhuang.sdk.model;

import com.yanhuang.sdk.internal.JsonUtils;
import com.yanhuang.sdk.YanHuangException;

import org.json.JSONObject;

public final class ExperimentMetricResult {
    private final String id;
    private final String reportId;
    private final String experimentId;
    private final String variantId;
    private final String metricName;
    private final double value;
    private final long count;
    private final String reportedAt;

    ExperimentMetricResult(JSONObject json) {
        this.id = JsonUtils.optNullableString(json, "id");
        this.reportId = JsonUtils.optNullableString(json, "report_id");
        this.experimentId = JsonUtils.optNullableString(json, "experiment_id");
        this.variantId = JsonUtils.optNullableString(json, "variant_id");
        this.metricName = JsonUtils.optNullableString(json, "metric_name");
        this.value = json.optDouble("value", 0D);
        this.count = json.optLong("count", 1L);
        this.reportedAt = JsonUtils.optNullableString(json, "reported_at");
    }

    public String getId() {
        return id;
    }

    public String getReportId() {
        return reportId;
    }

    public String getExperimentId() {
        return experimentId;
    }

    public String getVariantId() {
        return variantId;
    }

    public String getMetricName() {
        return metricName;
    }

    public double getValue() {
        return value;
    }

    public long getCount() {
        return count;
    }

    public String getReportedAt() {
        return reportedAt;
    }

    public static ExperimentMetricResult fromJson(JSONObject json) throws YanHuangException {
        try {
            return new ExperimentMetricResult(json);
        } catch (Exception e) {
            throw YanHuangException.decoding(JsonUtils.nonNullMessage(e));
        }
    }
}
