package com.yanhuang.kmp

import com.yanhuang.kmp.core.YanHuangConfiguration
import com.yanhuang.kmp.core.YanHuangErrorCode
import com.yanhuang.kmp.core.YanHuangException
import com.yanhuang.kmp.device.DeviceProfile
import com.yanhuang.kmp.telemetry.TrackEvent
import io.ktor.client.HttpClient
import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.respond
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpStatusCode
import io.ktor.http.headersOf
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.JsonPrimitive
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.time.Duration.Companion.seconds

class YanHuangKmpClientTest {
    private fun configuration() = YanHuangConfiguration(
        baseUrl = "https://config.example.com",
        projectId = "11111111-1111-4111-8111-111111111111",
        environment = "dev",
        appKey = "test-app-key",
        packageName = "com.example.demo",
        deviceProfile = DeviceProfile(
            deviceId = "device-1",
            manufacturer = "Google",
            model = "Pixel",
            osVersion = "16",
            romVersion = "BP1A.250101.001",
        ),
    )

    @Test
    fun privacyGateBlocksRequests() = runTest {
        var requests = 0
        val client = YanHuangKmpClient(
            configuration(),
            HttpClient(MockEngine {
                requests++
                respond("""{"code":0,"data":{}}""", HttpStatusCode.OK, headersOf(HttpHeaders.ContentType, "application/json"))
            }),
        )
        assertFailsWith<YanHuangException> { client.fetchConfig() }
        assertEquals(0, requests)
        client.close()
    }

    @Test
    fun consentAllowsRequest() = runTest {
        val client = YanHuangKmpClient(
            configuration(),
            HttpClient(MockEngine {
                respond(
                    """{"code":0,"data":{"version":1,"configs":{"theme":{"type":"string","value":"dark"}}}}""",
                    HttpStatusCode.OK,
                    headersOf(HttpHeaders.ContentType, "application/json"),
                )
            }),
        )
        client.setPrivacy(agreed = true, policyVersion = "v1")
        assertEquals("dark", client.fetchConfig().getString("theme"))
        client.close()
    }

    @Test
    fun eventValueLimitIsEnforcedLocally() = runTest {
        val client = YanHuangKmpClient(
            configuration(),
            HttpClient(MockEngine {
                respond("""{"code":0,"data":{"accepted":1,"rejected":0}}""")
            }),
        )
        client.setPrivacy(agreed = true, policyVersion = "v1")
        val error = assertFailsWith<YanHuangException> {
            client.reportEvents(
                listOf(
                    TrackEvent(
                        eventName = "large",
                        eventTime = "2026-12-29T00:00:00Z",
                        properties = mapOf("payload" to JsonPrimitive("x".repeat(10 * 1024 * 1024 + 1))),
                    ),
                ),
            )
        }
        assertEquals(YanHuangErrorCode.EVENT_VALUE_TOO_LARGE, error.code)
        client.close()
    }
}
