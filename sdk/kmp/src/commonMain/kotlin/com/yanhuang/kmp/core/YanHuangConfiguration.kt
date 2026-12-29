package com.yanhuang.kmp.core

import com.yanhuang.kmp.device.DeviceProfile
import io.ktor.http.Url
import io.ktor.http.URLBuilder
import io.ktor.http.URLProtocol
import io.ktor.http.appendPathSegments
import io.ktor.http.takeFrom
import kotlin.time.Duration
import kotlin.time.Duration.Companion.seconds

class YanHuangConfiguration(
    baseUrl: String,
    val projectId: String,
    val environment: String,
    val appKey: String,
    val packageName: String,
    val deviceProfile: DeviceProfile,
    val groupCode: String? = null,
    val apiBasePath: String = "/api/v1",
    val timeout: Duration = 10.seconds,
) {
    val baseUri: Url = normalizeUrl(baseUrl)
    val normalizedApiBasePath: String = normalizeBasePath(apiBasePath)

    init {
        requireNotBlank(projectId, "projectId")
        requireNotBlank(environment, "environment")
        requireNotBlank(appKey, "appKey")
        requireNotBlank(packageName, "packageName")
        requireNotBlank(deviceProfile.deviceId, "deviceProfile.deviceId")
        if (timeout <= Duration.ZERO || timeout.isNegative()) {
            throw YanHuangException(YanHuangErrorCode.INVALID_CONFIGURATION, "timeout must be greater than zero")
        }
    }

    fun configUrl(profile: DeviceProfile, overrideGroupCode: String? = groupCode): String {
        val builder = apiUrl(listOf("configs", projectId, environment, overrideGroupCode))
        builder.parameters.append("app_key", appKey)
        builder.parameters.append("package_name", packageName)
        builder.parameters.append("device_id", profile.deviceId)
        profile.manufacturer?.let { builder.parameters.append("device_manufacturer", it) }
        profile.brand?.let { builder.parameters.append("device_brand", it) }
        profile.model?.let { builder.parameters.append("device_model", it) }
        profile.os?.let { builder.parameters.append("device_os", it) }
        profile.osVersion?.let { builder.parameters.append("device_os_version", it) }
        profile.romVersion?.let { builder.parameters.append("device_rom_version", it) }
        profile.appVersion?.let { builder.parameters.append("app_version", it) }
        return builder.build().toString()
    }

    fun deviceUrl(action: String): String =
        apiUrl(listOf("device", projectId, environment, requireNotBlank(action, "action"))).build().toString()

    fun experimentMetricUrl(experimentId: String): String =
        apiUrl(listOf(
            "metrics",
            "experiments",
            requireNotBlank(experimentId, "experimentId"),
            "reports",
        )).build().toString()

    fun webSocketUrl(token: String, profile: DeviceProfile): String {
        val builder = apiUrl(listOf("ws", "configs", projectId, environment))
        builder.protocol = if (baseUri.protocol == URLProtocol.HTTPS) URLProtocol.WSS else URLProtocol.WS
        builder.parameters.append("token", requireNotBlank(token, "token"))
        builder.parameters.append("app_key", appKey)
        builder.parameters.append("package_name", packageName)
        builder.parameters.append("device_id", profile.deviceId)
        return builder.build().toString()
    }

    private fun apiUrl(segments: List<String?>): URLBuilder {
        val builder = URLBuilder().takeFrom(baseUri)
        val normalizedSegments = (normalizedApiBasePath.segments() + segments.flatMap { it?.segments().orEmpty() })
            .filter(String::isNotEmpty)
            .toTypedArray()
        builder.appendPathSegments(*normalizedSegments)
        return builder
    }
}

private fun normalizeUrl(value: String): Url {
    val trimmed = value.trim().trimEnd('/')
    val url = runCatching { Url(trimmed) }.getOrElse {
        throw YanHuangException(YanHuangErrorCode.INVALID_CONFIGURATION, "baseUrl is invalid")
    }
    if (url.protocol != URLProtocol.HTTP && url.protocol != URLProtocol.HTTPS) {
        throw YanHuangException(YanHuangErrorCode.INVALID_CONFIGURATION, "baseUrl must use http or https")
    }
    return url
}

private fun normalizeBasePath(value: String): String =
    value.trim().trim('/').also {
        if (it.isEmpty()) {
            throw YanHuangException(YanHuangErrorCode.INVALID_CONFIGURATION, "apiBasePath is required")
        }
    }

private fun requireNotBlank(value: String, field: String): String {
    if (value.isBlank()) {
        throw YanHuangException(YanHuangErrorCode.INVALID_CONFIGURATION, "$field is required")
    }
    return value.trim()
}

private fun String.segments(): List<String> = split('/').filter(String::isNotEmpty)
