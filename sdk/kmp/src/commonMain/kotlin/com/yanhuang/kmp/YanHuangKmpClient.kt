package com.yanhuang.kmp

import com.yanhuang.kmp.config.ConfigSnapshot
import com.yanhuang.kmp.config.DeviceResponse
import com.yanhuang.kmp.config.EventReportResult
import com.yanhuang.kmp.config.ExperimentMetricResult
import com.yanhuang.kmp.config.GroupConfigSnapshot
import com.yanhuang.kmp.core.YanHuangConfiguration
import com.yanhuang.kmp.core.YanHuangErrorCode
import com.yanhuang.kmp.core.YanHuangException
import com.yanhuang.kmp.device.DeviceProfile
import com.yanhuang.kmp.device.DeviceProfileProvider
import com.yanhuang.kmp.privacy.PrivacyGate
import com.yanhuang.kmp.telemetry.ConfigUpdateEvent
import com.yanhuang.kmp.telemetry.ExperimentMetricInput
import com.yanhuang.kmp.telemetry.TrackEvent
import com.yanhuang.kmp.telemetry.currentUtcIso8601
import com.yanhuang.kmp.telemetry.defaultEventId
import io.ktor.client.HttpClient
import io.ktor.client.call.body
import io.ktor.client.plugins.websocket.ws
import io.ktor.client.request.get
import io.ktor.client.request.header
import io.ktor.client.request.post
import io.ktor.client.request.setBody
import io.ktor.http.ContentType
import io.ktor.http.contentType
import io.ktor.websocket.Frame
import io.ktor.websocket.readText
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.intOrNull
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.serializer
import kotlin.time.Duration

class YanHuangKmpClient(
    val configuration: YanHuangConfiguration,
    private val httpClient: HttpClient = createDefaultHttpClient(configuration.timeout),
) : AutoCloseable {
    private val json = Json {
        ignoreUnknownKeys = true
        encodeDefaults = true
        explicitNulls = false
    }
    private val privacy = PrivacyGate(configuration.deviceProfile)

    val isPrivacyAgreed: Boolean get() = privacy.agreed
    val privacyPolicyVersion: String? get() = privacy.policyVersion

    fun setPrivacy(
        agreed: Boolean,
        policyVersion: String? = null,
        deviceProfile: DeviceProfile? = null,
        provider: DeviceProfileProvider? = null,
    ) {
        if (agreed) {
            privacy.agree(policyVersion, deviceProfile, provider)
        } else {
            privacy.revoke()
        }
    }

    fun effectiveDeviceProfile(): DeviceProfile = privacy.requireProfile()

    suspend fun fetchConfig(): ConfigSnapshot =
        decode(configuration.configUrl(privacy.requireProfile()))

    suspend fun fetchGroupConfig(groupCode: String? = configuration.groupCode): GroupConfigSnapshot =
        decode(configuration.configUrl(privacy.requireProfile(), groupCode))

    suspend fun registerDevice(consent: Boolean = false): DeviceResponse {
        val profile = privacy.requireProfile()
        return post(configuration.deviceUrl("register"), registerBody(profile, consent))
    }

    suspend fun heartbeat(): DeviceResponse {
        val profile = privacy.requireProfile()
        return post(configuration.deviceUrl("heartbeat"), profile.toJson())
    }

    suspend fun reportEvents(events: List<TrackEvent>): EventReportResult {
        if (events.isEmpty() || events.size > 100) {
            throw YanHuangException(YanHuangErrorCode.INVALID_EVENT, "events must contain 1 to 100 items")
        }
        val profile = privacy.requireProfile()
        events.forEach(::validateEvent)
        return post(
            configuration.deviceUrl("events"),
            JsonObject(
                mapOf(
                    "device" to profile.toJson(),
                    "events" to json.encodeToJsonElement(ListSerializer(TrackEvent.serializer()), events),
                ),
            ),
        )
    }

    suspend fun reportExperimentMetric(input: ExperimentMetricInput): ExperimentMetricResult {
        val profile = privacy.requireProfile()
        return post(configuration.experimentMetricUrl(input.experimentId), metricBody(input, profile.deviceId))
    }

    fun observeConfigUpdates(token: String): Flow<ConfigUpdateEvent> = flow {
        val profile = privacy.requireProfile()
        httpClient.ws(configuration.webSocketUrl(token, profile)) {
            for (frame in incoming) {
                if (frame is Frame.Text) {
                    emit(json.decodeFromString(ConfigUpdateEvent.serializer(), frame.readText()))
                }
            }
        }
    }

    override fun close() {
        httpClient.close()
    }

    private suspend inline fun <reified T> decode(url: String): T =
        json.decodeFromJsonElement(serializer(), decodeData(url, null))

    private suspend inline fun <reified T> post(url: String, body: JsonObject): T =
        json.decodeFromJsonElement(serializer(), decodeData(url, body))

    private suspend fun decodeData(url: String, body: JsonObject?): JsonObject {
        val text: String = try {
            if (body == null) {
                httpClient.get(url) {
                    header("Accept", "application/json")
                    header("User-Agent", USER_AGENT)
                }.body()
            } else {
                httpClient.post(url) {
                    header("Accept", "application/json")
                    header("User-Agent", USER_AGENT)
                    contentType(ContentType.Application.Json)
                    setBody(json.encodeToString(JsonObject.serializer(), body))
                }.body()
            }
        } catch (error: YanHuangException) {
            throw error
        } catch (error: Throwable) {
            throw YanHuangException(YanHuangErrorCode.TRANSPORT, error.message ?: "transport failure")
        }

        val envelope = try {
            json.parseToJsonElement(text).jsonObject
        } catch (error: Throwable) {
            throw YanHuangException(YanHuangErrorCode.DECODING, "server response is not valid JSON")
        }
        val code = (envelope["code"] as? JsonPrimitive)?.intOrNull
        if (code != null && code != 0) {
            throw YanHuangException(
                YanHuangErrorCode.API,
                envelope["error"]?.jsonPrimitive?.contentOrNull ?: "server returned code $code",
                apiCode = code,
            )
        }
        return envelope["data"] as? JsonObject ?: JsonObject(emptyMap())
    }

    private fun DeviceProfile.toJson(): JsonObject = JsonObject(
        buildMap {
            put("device_id", JsonPrimitive(deviceId))
            manufacturer?.let { put("manufacturer", JsonPrimitive(it)) }
            brand?.let { put("brand", JsonPrimitive(it)) }
            model?.let { put("model", JsonPrimitive(it)) }
            os?.let { put("os", JsonPrimitive(it)) }
            osVersion?.let { put("os_version", JsonPrimitive(it)) }
            romVersion?.let { put("rom_version", JsonPrimitive(it)) }
            appVersion?.let { put("app_version", JsonPrimitive(it)) }
            networkType?.let { put("network_type", JsonPrimitive(it)) }
        },
    )

    private fun registerBody(profile: DeviceProfile, consent: Boolean): JsonObject =
        JsonObject(profile.toJson().toMutableMap().apply {
            put("app_key", JsonPrimitive(configuration.appKey))
            put("package_name", JsonPrimitive(configuration.packageName))
            put("consent", JsonPrimitive(consent))
            put("environment", JsonPrimitive(configuration.environment))
        })

    private fun metricBody(input: ExperimentMetricInput, deviceId: String): JsonObject = JsonObject(
        buildMap {
            put("variant_id", JsonPrimitive(input.variantId))
            put("metric_name", JsonPrimitive(input.metricName))
            put("value", JsonPrimitive(input.value))
            put("device_id", JsonPrimitive(input.deviceId ?: deviceId))
            put("report_id", JsonPrimitive(input.reportId ?: defaultEventId()))
            put("reported_at", JsonPrimitive(input.reportedAt ?: currentUtcIso8601()))
            put("metadata", input.metadata)
        },
    )

    private fun validateEvent(event: TrackEvent) {
        if (!EVENT_NAME_PATTERN.matches(event.eventName)) {
            throw YanHuangException(YanHuangErrorCode.INVALID_EVENT, "invalid event name: ${event.eventName}")
        }
        if (event.properties.size > 100) {
            throw YanHuangException(YanHuangErrorCode.INVALID_EVENT, "an event may contain at most 100 properties")
        }
        event.properties.forEach { (key, value) ->
            val size = json.encodeToString(value).encodeToByteArray().size
            if (size > MAX_EVENT_VALUE_BYTES) {
                throw YanHuangException(
                    YanHuangErrorCode.EVENT_VALUE_TOO_LARGE,
                    "event property '$key' exceeds 10 MiB",
                )
            }
        }
    }

    private companion object {
        const val USER_AGENT = "YanHuangSDK-KMP/0.3.0"
        val EVENT_NAME_PATTERN = Regex("^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$")
        const val MAX_EVENT_VALUE_BYTES = 10 * 1024 * 1024
    }
}

internal expect fun createDefaultHttpClient(timeout: Duration): HttpClient
