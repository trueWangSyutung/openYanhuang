package com.yanhuang.kmp

import io.ktor.client.HttpClient
import io.ktor.client.engine.okhttp.OkHttp
import kotlin.time.Duration

actual fun createDefaultHttpClient(timeout: Duration): HttpClient = HttpClient(OkHttp) {
    defaultYanHuangHttpClientConfig(timeout)
}
