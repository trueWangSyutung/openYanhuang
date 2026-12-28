package com.yanhuang.sdk.model;

import com.yanhuang.sdk.internal.JsonUtils;

import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.Map;

public final class TrackEvent {
    private final String eventId;
    private final String name;
    private final Long eventTimeMillis;
    private final Map<String, Object> properties;

    private TrackEvent(Builder builder) {
        this.eventId = builder.eventId;
        this.name = builder.name;
        this.eventTimeMillis = builder.eventTimeMillis;
        this.properties = Collections.unmodifiableMap(new LinkedHashMap<>(builder.properties));
    }

    public static Builder builder(String name) {
        return new Builder(name);
    }

    public String getEventId() {
        return eventId;
    }

    public String getName() {
        return name;
    }

    public Long getEventTimeMillis() {
        return eventTimeMillis;
    }

    public Map<String, Object> getProperties() {
        return properties;
    }

    public static final class Builder {
        private final String name;
        private final Map<String, Object> properties = new LinkedHashMap<>();
        private String eventId;
        private Long eventTimeMillis;

        private Builder(String name) {
            this.name = name;
        }

        public Builder eventId(String eventId) {
            this.eventId = eventId;
            return this;
        }

        public Builder eventTimeMillis(long eventTimeMillis) {
            this.eventTimeMillis = eventTimeMillis;
            return this;
        }

        public Builder property(String key, Object value) {
            this.properties.put(key, value);
            return this;
        }

        public Builder properties(Map<String, Object> properties) {
            this.properties.putAll(properties);
            return this;
        }

        public TrackEvent build() {
            return new TrackEvent(this);
        }
    }
}
