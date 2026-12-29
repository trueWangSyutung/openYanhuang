package com.yanhuang.sdk;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertNotNull;
import static org.junit.Assert.assertNull;
import static org.junit.Assert.assertThrows;
import static org.junit.Assert.assertTrue;
import static org.junit.Assert.fail;

import com.yanhuang.sdk.model.ConfigSnapshot;
import com.yanhuang.sdk.model.ConfigUpdatedEvent;
import com.yanhuang.sdk.model.ConfigValue;
import com.yanhuang.sdk.model.DeviceProfile;
import com.yanhuang.sdk.model.DeviceResponse;
import com.yanhuang.sdk.model.EventReportResult;
import com.yanhuang.sdk.model.ExperimentMetricInput;
import com.yanhuang.sdk.model.ExperimentMetricResult;
import com.yanhuang.sdk.model.GroupConfigSnapshot;
import com.yanhuang.sdk.model.TrackEvent;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicReference;
import okhttp3.HttpUrl;
import okhttp3.Response;
import okhttp3.WebSocket;
import okhttp3.WebSocketListener;
import okhttp3.mockwebserver.MockResponse;
import okhttp3.mockwebserver.MockWebServer;
import okhttp3.mockwebserver.RecordedRequest;
import org.json.JSONObject;
import org.junit.After;
import org.junit.Before;
import org.junit.Test;

public class YanHuangClientTest {
    private MockWebServer server;
    private String baseUrl;
    private volatile String liveDeviceId = "live-1";

    @Before
    public void setUp() throws Exception {
        server = new MockWebServer();
        server.start();
        baseUrl = server.url("/").toString();
    }

    @After
    public void tearDown() throws Exception {
        if (server != null) {
            server.shutdown();
        }
    }

    private YanHuangConfiguration configuration(String groupCode) throws YanHuangException {
        YanHuangConfiguration.Builder builder = YanHuangConfiguration.builder(
            baseUrl,
            "proj_123",
            "production",
            "ak_demo",
            "com.example.demo",
            DeviceProfile.builder("device-1")
                .manufacturer("Google")
                .brand("Google")
                .model("Pixel 8")
                .os("Android")
                .osVersion("15")
                .romVersion("AP4A.250105.002")
                .appVersion("2.0.0")
                .build()
        );
        if (groupCode != null) {
            builder.groupCode(groupCode);
        }
        return builder.build();
    }

    private YanHuangClient clientFor(YanHuangConfiguration config) {
        YanHuangClient client = new YanHuangClient(config);
        client.setPrivacy(true, "test-privacy-2026-12", config.getDeviceProfile());
        return client;
    }

    private static MockResponse jsonResponse(int status, String body) {
        return new MockResponse()
            .setResponseCode(status)
            .setHeader("Content-Type", "application/json")
            .setBody(body);
    }

    @Test
    public void configUrlIncludesPathAndQueryParameters() throws Exception {
        String url = configuration(null).configUrl();
        HttpUrl parsed = HttpUrl.parse(url);
        assertNotNull(parsed);
        assertEquals("/api/v1/configs/proj_123/production", parsed.encodedPath());
        assertEquals("ak_demo", parsed.queryParameter("app_key"));
        assertEquals("com.example.demo", parsed.queryParameter("package_name"));
        assertEquals("device-1", parsed.queryParameter("device_id"));
        assertEquals("Google", parsed.queryParameter("device_manufacturer"));
        assertEquals("Google", parsed.queryParameter("device_brand"));
        assertEquals("Pixel 8", parsed.queryParameter("device_model"));
        assertEquals("Android", parsed.queryParameter("device_os"));
        assertEquals("15", parsed.queryParameter("device_os_version"));
        assertEquals("AP4A.250105.002", parsed.queryParameter("device_rom_version"));
        assertEquals("2.0.0", parsed.queryParameter("app_version"));
    }

    @Test
    public void configUrlSupportsGroupOverrideAndBasePathPrefix() throws Exception {
        YanHuangConfiguration config = configuration("homepage");
        assertEquals(
            "/api/v1/configs/proj_123/production/homepage",
            HttpUrl.parse(config.configUrl()).encodedPath()
        );
        assertEquals(
            "/api/v1/configs/proj_123/production/checkout",
            HttpUrl.parse(config.configUrl("checkout")).encodedPath()
        );

        MockWebServer prefixedServer = new MockWebServer();
        prefixedServer.start();
        try {
            YanHuangConfiguration prefixed = YanHuangConfiguration.builder(
                prefixedServer.url("/gateway/").toString(),
                "proj_123",
                "production",
                "ak_demo",
                "com.example.demo",
                DeviceProfile.builder("device-1").build()
            ).build();
            assertEquals(
                "/gateway/api/v1/configs/proj_123/production",
                HttpUrl.parse(prefixed.configUrl()).encodedPath()
            );
        } finally {
            prefixedServer.shutdown();
        }
    }

    @Test
    public void webSocketUrlMapsSchemeToWsOrWss() throws Exception {
        YanHuangConfiguration httpConfig = configuration(null);
        String wsUrl = httpConfig.webSocketUrl("jwt-token");
        assertTrue(wsUrl.startsWith("ws://"));
        HttpUrl parsedWs = HttpUrl.parse(wsUrl.replaceFirst("^ws://", "http://"));
        assertNotNull(parsedWs);
        assertEquals("/api/v1/ws/configs/proj_123/production", parsedWs.encodedPath());
        assertEquals("jwt-token", parsedWs.queryParameter("token"));

        YanHuangConfiguration httpsConfig = YanHuangConfiguration.builder(
            "https://config.example.com/",
            "proj_123",
            "production",
            "ak_demo",
            "com.example.demo",
            DeviceProfile.builder("device-1").build()
        ).build();
        String wssUrl = httpsConfig.webSocketUrl("jwt-token");
        assertTrue(wssUrl.startsWith("wss://config.example.com/api/v1/ws/configs/proj_123/production"));
        assertTrue(wssUrl.contains("token=jwt-token"));
    }

    @Test
    public void invalidConfigurationRejectsBlankAppKey() {
        YanHuangException error = assertThrows(YanHuangException.class, () ->
            YanHuangConfiguration.builder(
                "https://config.example.com",
                "proj_123",
                "production",
                "  ",
                "com.example.demo",
                DeviceProfile.builder("device-1").build()
            ).build()
        );
        assertEquals(YanHuangException.Kind.INVALID_CONFIGURATION, error.getKind());
        assertFalse(error.getMessage().isEmpty());
    }

    @Test
    public void invalidConfigurationRejectsBlankDeviceId() {
        YanHuangException error = assertThrows(YanHuangException.class, () ->
            YanHuangConfiguration.builder(
                "https://config.example.com",
                "proj_123",
                "production",
                "ak_demo",
                "com.example.demo",
                DeviceProfile.builder("  ").build()
            ).build()
        );
        assertEquals(YanHuangException.Kind.INVALID_CONFIGURATION, error.getKind());
    }

    @Test
    public void fetchConfigSuccess() throws Exception {
        server.enqueue(jsonResponse(200, "{"
            + "\"code\":0,"
            + "\"data\":{"
            + "\"configs\":{"
            + "\"app_title\":{\"type\":\"string\",\"value\":\"YanHuang\"},"
            + "\"enable_cache\":{\"type\":\"boolean\",\"value\":true},"
            + "\"max_retry\":{\"type\":\"number\",\"value\":5},"
            + "\"ratio\":{\"type\":\"number\",\"value\":0.75}"
            + "},"
            + "\"version\":3"
            + "}"
            + "}"));
        YanHuangClient client = clientFor(configuration(null));

        ConfigSnapshot snapshot = client.fetchConfig();
        assertEquals(3, snapshot.getVersion());
        assertEquals("YanHuang", snapshot.getString("app_title"));
        assertTrue(snapshot.getBoolean("enable_cache"));
        assertEquals(5, snapshot.getInt("max_retry"));
        assertEquals(0.75D, snapshot.getDouble("ratio"), 0.0001D);
        assertEquals(9, snapshot.getInt("missing", 9));
        assertNull(snapshot.get("missing"));

        RecordedRequest request = server.takeRequest();
        assertEquals("GET", request.getMethod());
        assertEquals("/api/v1/configs/proj_123/production", request.getPath().split("\\?")[0]);
        assertEquals("ak_demo", request.getRequestUrl().queryParameter("app_key"));
        assertEquals("application/json", request.getHeader("Accept"));
        assertTrue(request.getHeader("User-Agent").startsWith("YanHuangSDK-Android/"));
    }

    @Test
    public void fetchConfigIgnoresDefaultGroupCode() throws Exception {
        server.enqueue(jsonResponse(200, "{"
            + "\"code\":0,"
            + "\"data\":{\"configs\":{\"app_title\":{\"type\":\"string\",\"value\":\"Project\"}},\"version\":1}"
            + "}"));
        YanHuangClient client = clientFor(configuration("homepage_recommend"));

        ConfigSnapshot snapshot = client.fetchConfig();
        assertEquals("Project", snapshot.getString("app_title"));
        RecordedRequest request = server.takeRequest();
        assertEquals("/api/v1/configs/proj_123/production", request.getRequestUrl().encodedPath());
    }

    @Test
    public void fetchGroupConfigSuccessWithExperiment() throws Exception {
        server.enqueue(jsonResponse(200, "{"
            + "\"code\":0,"
            + "\"data\":{"
            + "\"config_group\":\"homepage_recommend\","
            + "\"configs\":{\"layout\":{\"type\":\"string\",\"value\":\"grid\"}},"
            + "\"experiment\":{\"id\":\"exp_1\",\"variant_id\":\"variant_b\"},"
            + "\"version\":2"
            + "}"
            + "}"));
        YanHuangClient client = clientFor(configuration("homepage_recommend"));

        GroupConfigSnapshot snapshot = client.fetchGroupConfig();
        assertEquals("homepage_recommend", snapshot.getGroupCode());
        assertEquals("grid", snapshot.getString("layout"));
        assertNotNull(snapshot.getExperiment());
        assertEquals("exp_1", snapshot.getExperiment().getId());
        assertEquals("variant_b", snapshot.getExperiment().getVariantId());
        assertEquals(2, snapshot.getVersion());

        RecordedRequest request = server.takeRequest();
        assertEquals(
            "/api/v1/configs/proj_123/production/homepage_recommend",
            request.getRequestUrl().encodedPath()
        );
    }

    @Test
    public void fetchGroupConfigRequiresGroupCode() throws Exception {
        YanHuangClient client = clientFor(configuration(null));
        YanHuangException error = assertThrows(YanHuangException.class, client::fetchGroupConfig);
        assertEquals(YanHuangException.Kind.INVALID_CONFIGURATION, error.getKind());
        assertEquals(0, server.getRequestCount());
    }

    @Test
    public void fetchConfigAsyncSuccess() throws Exception {
        server.enqueue(jsonResponse(200, "{"
            + "\"code\":0,"
            + "\"data\":{\"configs\":{\"theme\":{\"type\":\"string\",\"value\":\"dark\"}},\"version\":7}"
            + "}"));
        YanHuangClient client = clientFor(configuration(null));
        CountDownLatch latch = new CountDownLatch(1);
        AtomicReference<ConfigSnapshot> result = new AtomicReference<>();
        AtomicReference<YanHuangException> error = new AtomicReference<>();

        client.fetchConfig(new YanHuangClient.Callback<ConfigSnapshot>() {
            @Override
            public void onSuccess(ConfigSnapshot snapshot) {
                result.set(snapshot);
                latch.countDown();
            }

            @Override
            public void onError(YanHuangException exception) {
                error.set(exception);
                latch.countDown();
            }
        });

        assertTrue(latch.await(5, TimeUnit.SECONDS));
        assertNull(error.get());
        assertNotNull(result.get());
        assertEquals(7, result.get().getVersion());
        assertEquals("dark", result.get().getString("theme"));
    }

    @Test
    public void fetchGroupConfigAsyncRequiresGroupCode() throws Exception {
        YanHuangClient client = clientFor(configuration(null));
        CountDownLatch latch = new CountDownLatch(1);
        AtomicReference<YanHuangException> error = new AtomicReference<>();

        client.fetchGroupConfig(new YanHuangClient.Callback<GroupConfigSnapshot>() {
            @Override
            public void onSuccess(GroupConfigSnapshot snapshot) {
                latch.countDown();
            }

            @Override
            public void onError(YanHuangException exception) {
                error.set(exception);
                latch.countDown();
            }
        });

        assertTrue(latch.await(5, TimeUnit.SECONDS));
        assertNotNull(error.get());
        assertEquals(YanHuangException.Kind.INVALID_CONFIGURATION, error.get().getKind());
        assertEquals(0, server.getRequestCount());
    }

    @Test
    public void fetchConfigHttpError() throws Exception {
        server.enqueue(jsonResponse(401, "{\"error\":\"invalid app_key or package_name\"}"));
        YanHuangClient client = clientFor(configuration(null));
        YanHuangException error = assertThrows(YanHuangException.class, client::fetchConfig);
        assertEquals(YanHuangException.Kind.HTTP_STATUS, error.getKind());
        assertEquals(Integer.valueOf(401), error.getStatusCode());
        assertTrue(error.getMessage().contains("invalid app_key or package_name"));
    }

    @Test
    public void fetchConfigApiErrorWithNonZeroCode() throws Exception {
        server.enqueue(jsonResponse(200, "{\"code\":1001,\"error\":\"boom\"}"));
        YanHuangClient client = clientFor(configuration(null));
        YanHuangException error = assertThrows(YanHuangException.class, client::fetchConfig);
        assertEquals(YanHuangException.Kind.API_ERROR, error.getKind());
        assertEquals(Integer.valueOf(1001), error.getApiCode());
        assertTrue(error.getMessage().contains("boom"));
    }

    @Test
    public void fetchConfigDecodingError() throws Exception {
        server.enqueue(jsonResponse(200, "not-json"));
        YanHuangClient client = clientFor(configuration(null));
        YanHuangException error = assertThrows(YanHuangException.class, client::fetchConfig);
        assertEquals(YanHuangException.Kind.DECODING, error.getKind());
    }

    @Test
    public void fetchConfigTransportError() throws Exception {
        server.shutdown();
        server = null;
        YanHuangConfiguration config = YanHuangConfiguration.builder(
            "http://127.0.0.1:1",
            "proj_123",
            "production",
            "ak_demo",
            "com.example.demo",
            DeviceProfile.builder("device-1").build()
        ).timeoutMillis(2000).build();
        YanHuangClient client = clientFor(config);
        YanHuangException error = assertThrows(YanHuangException.class, client::fetchConfig);
        assertEquals(YanHuangException.Kind.TRANSPORT, error.getKind());
    }

    @Test
    public void configUpdatedEventDecoding() throws Exception {
        JSONObject json = new JSONObject("{"
            + "\"type\":\"config_updated\","
            + "\"project_id\":\"proj_123\","
            + "\"config_group\":\"default\","
            + "\"version\":4,"
            + "\"changed_keys\":[\"app_title\",\"enable_cache\"],"
            + "\"timestamp\":\"2026-01-01T00:00:00Z\""
            + "}");
        ConfigUpdatedEvent event = ConfigUpdatedEvent.fromJson(json);
        assertEquals("config_updated", event.getType());
        assertEquals("proj_123", event.getProjectId());
        assertNull(event.getEnvironment());
        assertEquals("default", event.getConfigGroup());
        assertEquals(4, event.getVersion());
        assertEquals(2, event.getChangedKeys().size());
        assertEquals("app_title", event.getChangedKeys().get(0));
        assertEquals("2026-01-01T00:00:00Z", event.getTimestamp());
    }

    @Test
    public void configValueHelpers() {
        assertEquals("5", new ConfigValue("number", 5).getString());
        assertEquals(5, new ConfigValue("number", 5).getInt());
        assertTrue(new ConfigValue("boolean", true).getBoolean(false));
        assertEquals("abc", new ConfigValue("string", "abc").getString("x"));
        assertEquals("fallback", new ConfigValue("string", null).getString("fallback"));
    }

    @Test
    public void sdkOperationsRequirePrivacyAgreement() throws Exception {
        YanHuangClient client = new YanHuangClient(configuration(null));
        assertFalse(client.isPrivacyAgreed());
        YanHuangException error = assertThrows(YanHuangException.class, client::fetchConfig);
        assertEquals(YanHuangException.Kind.PRIVACY_NOT_AGREED, error.getKind());
        assertEquals(0, server.getRequestCount());

        client.setPrivacy(true, "privacy-2026-12", configuration(null).getDeviceProfile());
        assertTrue(client.isPrivacyAgreed());
        assertEquals("privacy-2026-12", client.getPrivacyPolicyVersion());

        client.setPrivacy(false);
        assertFalse(client.isPrivacyAgreed());
        assertNull(client.getPrivacyPolicyVersion());
    }

    @Test
    public void privacyDeviceProfileIsFetchedForEveryRequest() throws Exception {
        server.enqueue(jsonResponse(200, "{\"code\":0,\"data\":{\"configs\":{},\"version\":1}}"));
        server.enqueue(jsonResponse(200, "{\"code\":0,\"data\":{\"configs\":{},\"version\":1}}"));

        YanHuangClient client = new YanHuangClient(configuration(null));
        client.setPrivacy(true, "2026-12", () -> DeviceProfile.builder(liveDeviceId).build());

        liveDeviceId = "live-1";
        client.fetchConfig();
        assertEquals("live-1", server.takeRequest().getRequestUrl().queryParameter("device_id"));

        liveDeviceId = "live-2";
        client.fetchConfig();
        assertEquals("live-2", server.takeRequest().getRequestUrl().queryParameter("device_id"));
    }

    @Test
    public void deviceUrlUsesProjectAndEnvironment() throws Exception {
        assertEquals(
            "/api/v1/device/proj_123/production/register",
            HttpUrl.parse(configuration(null).deviceUrl("register")).encodedPath()
        );
    }

    @Test
    public void registerDeviceSuccess() throws Exception {
        server.enqueue(jsonResponse(200, "{"
            + "\"code\":0,"
            + "\"data\":{"
            + "\"id\":\"device-uuid\","
            + "\"project_id\":\"proj_123\","
            + "\"environment\":\"production\","
            + "\"device_id\":\"device-1\","
            + "\"app_id\":\"app-uuid\","
            + "\"manufacturer\":\"Google\","
            + "\"brand\":\"Google\","
            + "\"model\":\"Pixel 8\","
            + "\"os\":\"Android\","
            + "\"os_version\":\"15\","
            + "\"rom_version\":\"AP4A.250105.002\","
            + "\"app_version\":\"2.0.0\","
            + "\"status\":\"registered\","
            + "\"consent_granted\":true,"
            + "\"first_seen_at\":\"2026-01-01T00:00:00Z\","
            + "\"last_seen_at\":\"2026-01-01T00:01:00Z\","
            + "\"event_count\":2,"
            + "\"online\":true"
            + "}}"));
        YanHuangClient client = clientFor(configuration(null));

        DeviceResponse device = client.registerDevice(true);
        assertEquals("device-uuid", device.getId());
        assertEquals("device-1", device.getDeviceId());
        assertEquals("registered", device.getStatus());
        assertTrue(device.isConsentGranted());
        assertTrue(device.isOnline());
        assertEquals(2L, device.getEventCount());

        RecordedRequest request = server.takeRequest();
        assertEquals("POST", request.getMethod());
        assertEquals("/api/v1/device/proj_123/production/register", request.getPath().split("\\?")[0]);
        JSONObject body = new JSONObject(request.getBody().readUtf8());
        assertEquals("ak_demo", body.getString("app_key"));
        assertEquals("device-1", body.getString("device_id"));
        assertTrue(body.getBoolean("consent"));
    }

    @Test
    public void reportEventsSuccessAndRequestPayload() throws Exception {
        server.enqueue(jsonResponse(200, "{\"code\":0,\"data\":{\"accepted\":1,\"duplicate\":0}}"));
        YanHuangClient client = clientFor(configuration(null));
        TrackEvent event = TrackEvent.builder("checkout.completed")
            .eventId("event-1")
            .eventTimeMillis(0L)
            .property("count", 3)
            .property("items", java.util.Arrays.asList("apple", "orange"))
            .build();

        EventReportResult result = client.reportEvents(java.util.Collections.singletonList(event));
        assertEquals(1, result.getAccepted());
        assertEquals(0, result.getDuplicate());

        RecordedRequest request = server.takeRequest();
        JSONObject body = new JSONObject(request.getBody().readUtf8());
        assertEquals("device-1", body.getString("device_id"));
        JSONObject first = body.getJSONArray("events").getJSONObject(0);
        assertEquals("event-1", first.getString("event_id"));
        assertEquals("checkout.completed", first.getString("event_name"));
        assertEquals("1970-01-01T00:00:00.000Z", first.getString("event_time"));
        assertEquals(3, first.getJSONObject("properties").getInt("count"));
        assertEquals(2, first.getJSONObject("properties").getJSONArray("items").length());
    }

    @Test
    public void reportEventsRejectsOversizedValue() throws Exception {
        YanHuangClient client = clientFor(configuration(null));
        TrackEvent event = TrackEvent.builder("large.event")
            .property("payload", repeat('x', 10_485_761))
            .build();
        YanHuangException error = assertThrows(YanHuangException.class,
            () -> client.reportEvents(java.util.Collections.singletonList(event)));
        assertEquals(YanHuangException.Kind.EVENT_VALUE_TOO_LARGE, error.getKind());
        assertEquals(0, server.getRequestCount());
    }

    @Test
    public void reportEventsRejectsEmptyBatch() throws Exception {
        YanHuangClient client = clientFor(configuration(null));
        YanHuangException error = assertThrows(YanHuangException.class,
            () -> client.reportEvents(java.util.Collections.emptyList()));
        assertEquals(YanHuangException.Kind.INVALID_EVENT, error.getKind());
        assertEquals(0, server.getRequestCount());
    }

    @Test
    public void reportEventsAsyncSuccess() throws Exception {
        server.enqueue(jsonResponse(200, "{\"code\":0,\"data\":{\"accepted\":1,\"duplicate\":0}}"));
        YanHuangClient client = clientFor(configuration(null));
        CountDownLatch latch = new CountDownLatch(1);
        AtomicReference<EventReportResult> result = new AtomicReference<>();
        AtomicReference<YanHuangException> error = new AtomicReference<>();

        client.reportEvents(
            java.util.Collections.singletonList(TrackEvent.builder("app.open").build()),
            new YanHuangClient.Callback<EventReportResult>() {
                @Override
                public void onSuccess(EventReportResult value) {
                    result.set(value);
                    latch.countDown();
                }

                @Override
                public void onError(YanHuangException exception) {
                    error.set(exception);
                    latch.countDown();
                }
            }
        );

        assertTrue(latch.await(5, TimeUnit.SECONDS));
        assertNull(error.get());
        assertNotNull(result.get());
        assertEquals(1, result.get().getAccepted());
    }

    @Test
    public void reportExperimentMetricSuccess() throws Exception {
        server.enqueue(jsonResponse(200, "{"
            + "\"code\":0,"
            + "\"data\":{"
            + "\"id\":\"row-uuid\","
            + "\"report_id\":\"report-1\","
            + "\"project_id\":\"proj_123\","
            + "\"experiment_id\":\"exp_1\","
            + "\"variant_id\":\"variant-1\","
            + "\"metric_name\":\"conversion\","
            + "\"value\":1,"
            + "\"count\":1,"
            + "\"reported_at\":\"2026-01-01T00:00:00Z\","
            + "\"ingested_at\":\"2026-01-01T00:00:01Z\""
            + "}}"));
        YanHuangClient client = clientFor(configuration(null));

        ExperimentMetricResult result = client.reportExperimentMetric(
            ExperimentMetricInput.builder("exp_1", "variant-1", "conversion", 1D)
                .reportId("report-1")
                .build()
        );
        assertEquals("report-1", result.getReportId());
        assertEquals("conversion", result.getMetricName());

        RecordedRequest request = server.takeRequest();
        assertEquals("POST", request.getMethod());
        assertEquals("/api/v1/metrics/experiments/exp_1/reports", request.getPath().split("\\?")[0]);
        JSONObject body = new JSONObject(request.getBody().readUtf8());
        assertEquals("proj_123", body.getString("project_id"));
        assertEquals("device-1", body.getString("device_id"));
        assertEquals("variant-1", body.getString("variant_id"));
    }

    @Test
    public void webSocketReceivesConfigUpdatedEvent() throws Exception {
        server.enqueue(new MockResponse().withWebSocketUpgrade(new WebSocketListener() {
            @Override
            public void onOpen(WebSocket webSocket, Response response) {
                webSocket.send("{"
                    + "\"type\":\"config_updated\","
                    + "\"project_id\":\"proj_123\","
                    + "\"environment\":\"production\","
                    + "\"config_group\":\"default\","
                    + "\"version\":8,"
                    + "\"changed_keys\":[\"app_title\"]"
                    + "}");
            }
        }));
        YanHuangClient client = clientFor(configuration(null));
        CountDownLatch latch = new CountDownLatch(1);
        AtomicReference<ConfigUpdatedEvent> eventRef = new AtomicReference<>();
        AtomicReference<YanHuangException> errorRef = new AtomicReference<>();

        ConfigUpdateSubscription subscription = client.observeConfigUpdates(
            "jwt-token",
            new YanHuangClient.ConfigUpdateListener() {
                @Override
                public void onEvent(ConfigUpdatedEvent event) {
                    eventRef.set(event);
                    latch.countDown();
                }

                @Override
                public void onError(YanHuangException error) {
                    errorRef.set(error);
                    latch.countDown();
                }
            }
        );

        RecordedRequest handshake = server.takeRequest(5, TimeUnit.SECONDS);
        assertNotNull(handshake);
        assertEquals("/api/v1/ws/configs/proj_123/production", handshake.getRequestUrl().encodedPath());
        assertEquals("jwt-token", handshake.getRequestUrl().queryParameter("token"));
        assertTrue(latch.await(5, TimeUnit.SECONDS));
        subscription.cancel();

        assertNull(errorRef.get());
        assertNotNull(eventRef.get());
        assertEquals("config_updated", eventRef.get().getType());
        assertEquals("production", eventRef.get().getEnvironment());
        assertEquals(8, eventRef.get().getVersion());
        assertEquals(1, eventRef.get().getChangedKeys().size());
        assertTrue(subscription.isCancelled());
    }

    @Test
    public void webSocketMalformedMessageReportsDecodingError() throws Exception {
        server.enqueue(new MockResponse().withWebSocketUpgrade(new WebSocketListener() {
            @Override
            public void onOpen(WebSocket webSocket, Response response) {
                webSocket.send("not-json");
            }
        }));
        YanHuangClient client = clientFor(configuration(null));
        CountDownLatch latch = new CountDownLatch(1);
        AtomicReference<YanHuangException> errorRef = new AtomicReference<>();

        ConfigUpdateSubscription subscription = client.observeConfigUpdates(
            "jwt-token",
            new YanHuangClient.ConfigUpdateListener() {
                @Override
                public void onEvent(ConfigUpdatedEvent event) {
                    latch.countDown();
                }

                @Override
                public void onError(YanHuangException error) {
                    errorRef.set(error);
                    latch.countDown();
                }
            }
        );

        assertTrue(latch.await(5, TimeUnit.SECONDS));
        subscription.cancel();
        assertNotNull(errorRef.get());
        assertEquals(YanHuangException.Kind.DECODING, errorRef.get().getKind());
    }

    @Test
    public void webSocketBlankTokenRejected() throws Exception {
        YanHuangClient client = clientFor(configuration(null));
        YanHuangException error = assertThrows(
            YanHuangException.class,
            () -> client.observeConfigUpdates("  ", event -> fail("unexpected event"))
        );
        assertEquals(YanHuangException.Kind.INVALID_CONFIGURATION, error.getKind());
    }

    private static String repeat(char value, int count) {
        StringBuilder builder = new StringBuilder(count);
        for (int i = 0; i < count; i++) {
            builder.append(value);
        }
        return builder.toString();
    }
}
