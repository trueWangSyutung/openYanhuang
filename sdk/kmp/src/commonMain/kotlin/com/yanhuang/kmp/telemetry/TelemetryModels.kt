package com.yanhuang.kmp.telemetry

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject

@Serializable
data class TrackEvent(
    @SerialName("event_id") val eventId: String = defaultEventId(),
    @SerialName("event_name") val eventName: String,
    @SerialName("event_time") val eventTime: String,
    val properties: Map<String, JsonElement> = emptyMap(),
)

@Serializable
data class ExperimentMetricInput(
    @SerialName("experiment_id") val experimentId: String,
    @SerialName("variant_id") val variantId: String,
    @SerialName("metric_name") val metricName: String,
    val value: Double,
    @SerialName("device_id") val deviceId: String? = null,
    @SerialName("report_id") val reportId: String? = defaultEventId(),
    @SerialName("reported_at") val reportedAt: String? = null,
    val metadata: JsonObject = JsonObject(emptyMap()),
)

@Serializable
data class ConfigUpdateEvent(
    @SerialName("project_id") val projectId: String,
    val environment: String,
    val type: String = "config_update",
    val version: Int? = null,
)

expect fun defaultEventId(): String

expect fun currentUtcIso8601(): String

