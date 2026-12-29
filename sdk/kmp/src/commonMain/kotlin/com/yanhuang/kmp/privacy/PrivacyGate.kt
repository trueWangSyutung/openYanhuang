package com.yanhuang.kmp.privacy

import com.yanhuang.kmp.core.YanHuangErrorCode
import com.yanhuang.kmp.core.YanHuangException
import com.yanhuang.kmp.device.DeviceProfile
import com.yanhuang.kmp.device.DeviceProfileProvider

class PrivacyGate(private val fallback: DeviceProfile) {
    var agreed: Boolean = false
        private set
    var policyVersion: String? = null
        private set

    private var provider: DeviceProfileProvider? = null
    private var manualProfile: DeviceProfile? = null

    fun agree(policyVersion: String?, profile: DeviceProfile?, profileProvider: DeviceProfileProvider?) {
        agreed = true
        this.policyVersion = policyVersion?.takeIf(String::isNotBlank)
        manualProfile = profile
        provider = profileProvider
    }

    fun revoke() {
        agreed = false
        policyVersion = null
        manualProfile = null
        provider = null
    }

    fun requireProfile(): DeviceProfile {
        if (!agreed) {
            throw YanHuangException(
                YanHuangErrorCode.PRIVACY_NOT_AGREED,
                "User privacy consent is required before SDK data access",
            )
        }
        val profile = provider?.current() ?: manualProfile ?: fallback
        if (profile.deviceId.isBlank()) {
            throw YanHuangException(
                YanHuangErrorCode.INVALID_CONFIGURATION,
                "deviceProfile.deviceId is required",
            )
        }
        manualProfile = profile
        return profile
    }
}
