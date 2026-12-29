package com.yanhuang.kmp.config

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.booleanOrNull
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.doubleOrNull
import kotlinx.serialization.json.longOrNull

@Serializable
data class ConfigValue(
    val type: String = "string",
    val value: JsonElement,
) {
    fun asString(default: String = ""): String =
        (value as? JsonPrimitive)?.contentOrNull ?: default

    fun asBoolean(default: Boolean = false): Boolean =
        (value as? JsonPrimitive)?.booleanOrNull
            ?: (value as? JsonPrimitive)?.contentOrNull?.let {
                it in setOf("1", "true", "yes", "on")
            }
            ?: default

    fun asLong(default: Long = 0L): Long =
        (value as? JsonPrimitive)?.longOrNull ?: default

    fun asDouble(default: Double = 0.0): Double =
        (value as? JsonPrimitive)?.doubleOrNull ?: default
}

@Serializable
data class ConfigSnapshot(
    val version: Int = 0,
    val configs: Map<String, ConfigValue> = emptyMap(),
) {
    fun getString(key: String, default: String = "") = configs[key]?.asString(default) ?: default
    fun getBoolean(key: String, default: Boolean = false) = configs[key]?.asBoolean(default) ?: default
    fun getLong(key: String, default: Long = 0L) = configs[key]?.asLong(default) ?: default
    fun getDouble(key: String, default: Double = 0.0) = configs[key]?.asDouble(default) ?: default
}

@Serializable
data class GroupConfigSnapshot(
    val version: Int = 0,
    val configs: Map<String, ConfigValue> = emptyMap(),
    val experiments: Map<String, ExperimentInfo> = emptyMap(),
) {
    fun getString(key: String, default: String = "") = configs[key]?.asString(default) ?: default
    fun getBoolean(key: String, default: Boolean = false) = configs[key]?.asBoolean(default) ?: default
    fun getLong(key: String, default: Long = 0L) = configs[key]?.asLong(default) ?: default
    fun getDouble(key: String, default: Double = 0.0) = configs[key]?.asDouble(default) ?: default
}

@Serializable
data class ExperimentInfo(
    @SerialName("experiment_id") val experimentId: String,
    @SerialName("variant_id") val variantId: String,
)

@Serializable
data class DeviceResponse(
    @SerialName("device_id") val deviceId: String = "",
    val status: String = "",
    val online: Boolean = false,
    @SerialName("last_seen_at") val lastSeenAt: String? = null,
)

@Serializable
data class EventReportResult(
    val accepted: Int = 0,
    val rejected: Int = 0,
)

@Serializable
data class ExperimentMetricResult(
    val accepted: Boolean = false,
    val duplicate: Boolean = false,
)
