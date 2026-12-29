package com.yanhuang.kmp.core

enum class YanHuangErrorCode {
    INVALID_CONFIGURATION,
    PRIVACY_NOT_AGREED,
    INVALID_EVENT,
    EVENT_VALUE_TOO_LARGE,
    TRANSPORT,
    API,
    DECODING,
}

class YanHuangException(
    val code: YanHuangErrorCode,
    override val message: String,
    val statusCode: Int? = null,
    val apiCode: Int? = null,
) : Exception(message)
