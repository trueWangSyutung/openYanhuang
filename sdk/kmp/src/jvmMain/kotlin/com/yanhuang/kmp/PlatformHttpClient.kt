package com.yanhuang.kmp

import io.ktor.client.HttpClient
import io.ktor.client.engine.okhttp.OkHttp
import io.ktor.client.plugins.HttpTimeout
import io.ktor.client.plugins.contentnegotiation.ContentNegotiation
import io.ktor.serialization.kotlinx.json.json
import kotlinx.serialization.json.Json
import kotlin.time.Duration

actual fun createDefaultHttpClient(timeout: Duration): HttpClient = HttpClient(OkHttp) {
    defaultYanHuangHttpClientConfig(timeout)
}
