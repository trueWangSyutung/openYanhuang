package com.yanhuang.sdk.model;

import com.yanhuang.sdk.internal.JsonUtils;

import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.Map;

public final class ExperimentMetricInput {
    private final String experimentId;
    private final String variantId;
    private final String metricName;
    private final double value;
    private final long count;
    private final String reportId;
    private final Long reportedAtMillis;
    private final Map<String, Object> metadata;

    private ExperimentMetricInput(Builder builder) {
        this.experimentId = builder.experimentId;
        this.variantId = builder.variantId;
        this.metricName = builder.metricName;
        this.value = builder.value;
        this.count = builder.count <= 0 ? 1 : builder.count;
        this.reportId = builder.reportId;
        this.reportedAtMillis = builder.reportedAtMillis;
        this.metadata = Collections.unmodifiableMap(new LinkedHashMap<>(builder.metadata));
    }

    public static Builder builder(String experimentId, String variantId, String metricName, double value) {
        return new Builder(experimentId, variantId, metricName, value);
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

    public String getReportId() {
        return reportId;
    }

    public Long getReportedAtMillis() {
        return reportedAtMillis;
    }

    public Map<String, Object> getMetadata() {
        return metadata;
    }

    public static final class Builder {
        private final String experimentId;
        private final String variantId;
        private final String metricName;
        private final double value;
        private final Map<String, Object> metadata = new LinkedHashMap<>();
        private long count = 1L;
        private String reportId;
        private Long reportedAtMillis;

        private Builder(String experimentId, String variantId, String metricName, double value) {
            this.experimentId = experimentId;
            this.variantId = variantId;
            this.metricName = metricName;
            this.value = value;
        }

        public Builder count(long count) {
            this.count = count;
            return this;
        }

        public Builder reportId(String reportId) {
            this.reportId = reportId;
            return this;
        }

        public Builder reportedAtMillis(long reportedAtMillis) {
            this.reportedAtMillis = reportedAtMillis;
            return this;
        }

        public Builder metadata(String key, Object value) {
            this.metadata.put(key, value);
            return this;
        }

        public ExperimentMetricInput build() {
            return new ExperimentMetricInput(this);
        }
    }
}
