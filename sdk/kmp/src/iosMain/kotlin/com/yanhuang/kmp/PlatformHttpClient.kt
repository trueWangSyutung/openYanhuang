package com.yanhuang.kmp

import io.ktor.client.HttpClient
import io.ktor.client.engine.darwin.Darwin
import kotlin.time.Duration

actual fun createDefaultHttpClient(timeout: Duration): HttpClient = HttpClient(Darwin) {
    defaultYanHuangHttpClientConfig(timeout)
}
