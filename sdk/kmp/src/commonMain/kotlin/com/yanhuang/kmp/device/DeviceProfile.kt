package com.yanhuang.kmp.device

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class DeviceProfile(
    @SerialName("device_id") val deviceId: String,
    val manufacturer: String? = null,
    val brand: String? = null,
    val model: String? = null,
    val os: String? = null,
    @SerialName("os_version") val osVersion: String? = null,
    @SerialName("rom_version") val romVersion: String? = null,
    @SerialName("app_version") val appVersion: String? = null,
    @SerialName("network_type") val networkType: String? = null,
)

fun interface DeviceProfileProvider {
    fun current(): DeviceProfile
}
