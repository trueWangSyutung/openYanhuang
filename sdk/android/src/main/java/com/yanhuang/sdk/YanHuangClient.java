package com.yanhuang.sdk;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Context;
import com.yanhuang.sdk.internal.JsonUtils;
import com.yanhuang.sdk.model.ConfigSnapshot;
import com.yanhuang.sdk.model.ConfigUpdatedEvent;
import com.yanhuang.sdk.model.DeviceProfile;
import com.yanhuang.sdk.model.DeviceResponse;
import com.yanhuang.sdk.model.EventReportResult;
import com.yanhuang.sdk.model.ExperimentInfo;
import com.yanhuang.sdk.model.ExperimentMetricInput;
import com.yanhuang.sdk.model.ExperimentMetricResult;
import com.yanhuang.sdk.model.GroupConfigSnapshot;
import com.yanhuang.sdk.model.TrackEvent;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.text.SimpleDateFormat;
import java.util.Date;
import java.util.List;
import java.util.Map;
import java.util.concurrent.Executor;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicBoolean;
import java.util.regex.Pattern;
import okhttp3.MediaType;
import okhttp3.OkHttpClient;
import okhttp3.Request;
import okhttp3.RequestBody;
import okhttp3.Response;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

public final class YanHuangClient {
    private static final String USER_AGENT = "YanHuangSDK-Android/0.1.0";
    private static final MediaType JSON_MEDIA_TYPE = MediaType.parse("application/json;charset=utf-8");
    private static final Pattern EVENT_NAME_PATTERN = Pattern.compile("[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}");
    private static final long MAX_EVENT_VALUE_BYTES = 10L * 1024 * 1024;
    private static final int MAX_EVENTS_PER_BATCH = 100;
    private static final int MAX_PROPERTIES_PER_EVENT = 100;

    public interface Callback<T> {
        void onSuccess(T result);

        void onError(YanHuangException error);
    }

    public interface DeviceProfileProvider {
        DeviceProfile get() throws YanHuangException;
    }

    public interface PrivacyCallback {
        void onGranted(DeviceProfile profile);

        void onDenied();

        void onError(YanHuangException error);
    }

    public interface ConfigUpdateListener {
        void onEvent(ConfigUpdatedEvent event);

        default void onError(YanHuangException error) {}

        default void onClosed(int code, String reason) {}
    }

    private interface ResponseParser<T> {
        T parse(Response response) throws IOException, YanHuangException;
    }

    private final YanHuangConfiguration configuration;
    private final OkHttpClient httpClient;
    private final Executor callbackExecutor;
    private final AtomicBoolean privacyAgreed = new AtomicBoolean(false);
    private volatile String privacyPolicyVersion;
    private volatile DeviceProfile effectiveDeviceProfile;
    private volatile DeviceProfileProvider privacyDeviceProfileProvider;

    public YanHuangClient(YanHuangConfiguration configuration) {
        this(configuration, createDefaultClient(configuration), Runnable::run);
    }

    public YanHuangClient(YanHuangConfiguration configuration, OkHttpClient httpClient) {
        this(configuration, httpClient, Runnable::run);
    }

    public YanHuangClient(
        YanHuangConfiguration configuration,
        OkHttpClient httpClient,
        Executor callbackExecutor
    ) {
        if (configuration == null) {
            throw new IllegalArgumentException("configuration == null");
        }
        if (httpClient == null) {
            throw new IllegalArgumentException("httpClient == null");
        }
        this.configuration = configuration;
        this.httpClient = httpClient;
        this.callbackExecutor = callbackExecutor != null ? callbackExecutor : Runnable::run;
    }

    public void setPrivacy(boolean agreed) {
        setPrivacy(agreed, null, null, null);
    }

    public void setPrivacy(boolean agreed, String policyVersion) {
        setPrivacy(agreed, policyVersion, null, null);
    }

    public void setPrivacy(boolean agreed, String policyVersion, DeviceProfile deviceProfile) {
        setPrivacy(agreed, policyVersion, deviceProfile, null);
    }

    public void setPrivacy(boolean agreed, String policyVersion, DeviceProfileProvider provider) {
        setPrivacy(agreed, policyVersion, null, provider);
    }

    private void setPrivacy(
        boolean agreed,
        String policyVersion,
        DeviceProfile deviceProfile,
        DeviceProfileProvider provider
    ) {
        if (agreed) {
            privacyPolicyVersion = policyVersion;
            effectiveDeviceProfile = deviceProfile;
            privacyDeviceProfileProvider = provider;
            if (deviceProfile == null && provider == null) {
                effectiveDeviceProfile = configuration.getDeviceProfile();
            }
            privacyAgreed.set(true);
        } else {
            privacyAgreed.set(false);
            privacyPolicyVersion = null;
            effectiveDeviceProfile = null;
            privacyDeviceProfileProvider = null;
        }
    }

    public void setPrivacy(Context context, boolean agreed, String policyVersion) throws YanHuangException {
        setPrivacy(context, agreed, policyVersion, null);
    }

    public void setPrivacy(Context context, boolean agreed, String policyVersion, DeviceProfile override) throws YanHuangException {
        if (!agreed) {
            setPrivacy(false, null, override, null);
            return;
        }
        if (context == null) {
            throw YanHuangException.invalidConfiguration("context is required to collect DeviceProfile");
        }
        final Context appContext = context.getApplicationContext();
        DeviceProfileProvider provider = appContext == null ? null : new DeviceProfileProvider() {
            @Override
            public DeviceProfile get() throws YanHuangException {
                return DeviceProfile.fromContext(appContext);
            }
        };
        setPrivacy(true, policyVersion, override, provider);
    }

    public void requestPrivacy(Context context, String title, String message, PrivacyCallback callback) {
        if (context == null || callback == null) {
            if (callback != null) {
                callback.onError(YanHuangException.invalidConfiguration("context and callback are required"));
            }
            return;
        }
        if (privacyAgreed.get()) {
            try {
                callback.onGranted(effectiveDeviceProfile());
            } catch (YanHuangException e) {
                callback.onError(e);
            }
            return;
        }
        if (!(context instanceof Activity)) {
            callback.onError(YanHuangException.invalidConfiguration("requestPrivacy requires an Activity context"));
            return;
        }

        final Activity activity = (Activity) context;
        final String dialogTitle = title != null ? title : "用户协议与隐私政策";
        final String dialogMessage = message != null ? message : "继续使用 YanHuang SDK 前，请同意用户协议与隐私政策。SDK 将获取设备品牌、型号、系统和应用版本等信息。";

        activity.runOnUiThread(() -> new AlertDialog.Builder(activity)
            .setTitle(dialogTitle)
            .setMessage(dialogMessage)
            .setCancelable(false)
            .setPositiveButton("同意", (dialog, which) -> {
                try {
                    setPrivacy(activity, true, "2026-12");
                    callback.onGranted(effectiveDeviceProfile());
                } catch (YanHuangException e) {
                    callback.onError(e);
                }
            })
            .setNegativeButton("不同意", (dialog, which) -> {
                setPrivacy(false);
                callback.onDenied();
            })
            .show());
    }

    public boolean isPrivacyAgreed() {
        return privacyAgreed.get();
    }

    public String getPrivacyPolicyVersion() {
        return privacyPolicyVersion;
    }

    public DeviceProfile effectiveDeviceProfile() throws YanHuangException {
        if (!privacyAgreed.get()) {
            throw YanHuangException.privacyNotAgreed();
        }
        DeviceProfileProvider provider = privacyDeviceProfileProvider;
        if (provider != null) {
            DeviceProfile profile = provider.get();
            if (profile == null) {
                throw YanHuangException.invalidConfiguration("DeviceProfile provider returned null");
            }
            return profile;
        }
        DeviceProfile profile = effectiveDeviceProfile;
        return profile != null ? profile : configuration.getDeviceProfile();
    }

    private static OkHttpClient createDefaultClient(YanHuangConfiguration configuration) {
        if (configuration == null) {
            throw new IllegalArgumentException("configuration == null");
        }
        return new OkHttpClient.Builder()
            .connectTimeout(configuration.getTimeoutMillis(), TimeUnit.MILLISECONDS)
            .readTimeout(configuration.getTimeoutMillis(), TimeUnit.MILLISECONDS)
            .writeTimeout(configuration.getTimeoutMillis(), TimeUnit.MILLISECONDS)
            .build();
    }

    public ConfigSnapshot fetchConfig() throws YanHuangException {
        DeviceProfile profile = effectiveDeviceProfile();
        Request request = buildRequest(configuration.projectConfigUrl(profile));
        try (Response response = httpClient.newCall(request).execute()) {
            return parseConfigResponse(response);
        } catch (IOException e) {
            throw YanHuangException.transport(JsonUtils.nonNullMessage(e));
        }
    }

    public void fetchConfig(Callback<ConfigSnapshot> callback) {
        try {
            DeviceProfile profile = effectiveDeviceProfile();
            enqueue(buildRequest(configuration.projectConfigUrl(profile)), this::parseConfigResponse, callback);
        } catch (YanHuangException e) {
            deliverError(callback, e);
        }
    }

    public GroupConfigSnapshot fetchGroupConfig() throws YanHuangException {
        return fetchGroupConfig(configuration.getGroupCode());
    }

    public GroupConfigSnapshot fetchGroupConfig(String groupCode) throws YanHuangException {
        DeviceProfile profile = effectiveDeviceProfile();
        String selectedGroup = resolveGroupCode(groupCode);
        Request request = buildRequest(configuration.configUrl(selectedGroup, profile));
        try (Response response = httpClient.newCall(request).execute()) {
            return parseGroupResponse(response);
        } catch (IOException e) {
            throw YanHuangException.transport(JsonUtils.nonNullMessage(e));
        }
    }

    public void fetchGroupConfig(Callback<GroupConfigSnapshot> callback) {
        fetchGroupConfig(configuration.getGroupCode(), callback);
    }

    public void fetchGroupConfig(String groupCode, Callback<GroupConfigSnapshot> callback) {
        String selectedGroup;
        DeviceProfile profile;
        try {
            profile = effectiveDeviceProfile();
            selectedGroup = resolveGroupCode(groupCode);
        } catch (YanHuangException e) {
            deliverError(callback, e);
            return;
        }
        enqueue(
            buildRequest(configuration.configUrl(selectedGroup, profile)),
            this::parseGroupResponse,
            callback
        );
    }

    public ConfigUpdateSubscription observeConfigUpdates(
        String token,
        ConfigUpdateListener listener
    ) throws YanHuangException {
        effectiveDeviceProfile();
        if (listener == null) {
            throw YanHuangException.invalidConfiguration("listener is required");
        }
        Request request = new Request.Builder().url(configuration.webSocketUrl(token)).build();
        OkHttpClient webSocketClient = httpClient.newBuilder()
            .readTimeout(0, TimeUnit.MILLISECONDS)
            .pingInterval(30, TimeUnit.SECONDS)
            .build();
        return new ConfigUpdateSubscription(webSocketClient, request, listener, callbackExecutor);
    }

    public DeviceResponse registerDevice(boolean consent) throws YanHuangException {
        DeviceProfile profile = effectiveDeviceProfile();
        Request request = buildPost(configuration.deviceUrl("register"), buildRegisterBody(consent, profile));
        return execute(request, this::parseDeviceResponse);
    }

    public void registerDevice(boolean consent, Callback<DeviceResponse> callback) {
        try {
            DeviceProfile profile = effectiveDeviceProfile();
            enqueue(
                buildPost(configuration.deviceUrl("register"), buildRegisterBody(consent, profile)),
                this::parseDeviceResponse,
                callback
            );
        } catch (YanHuangException e) {
            deliverError(callback, e);
        }
    }

    public DeviceResponse heartbeat() throws YanHuangException {
        DeviceProfile profile = effectiveDeviceProfile();
        Request request = buildPost(configuration.deviceUrl("heartbeat"), buildHeartbeatBody(profile));
        return execute(request, this::parseDeviceResponse);
    }

    public void heartbeat(Callback<DeviceResponse> callback) {
        try {
            DeviceProfile profile = effectiveDeviceProfile();
            enqueue(
                buildPost(configuration.deviceUrl("heartbeat"), buildHeartbeatBody(profile)),
                this::parseDeviceResponse,
                callback
            );
        } catch (YanHuangException e) {
            deliverError(callback, e);
        }
    }

    public EventReportResult reportEvents(List<TrackEvent> events) throws YanHuangException {
        DeviceProfile profile = effectiveDeviceProfile();
        Request request = buildPost(configuration.deviceUrl("events"), buildEventsBody(events, profile));
        return execute(request, this::parseEventReportResponse);
    }

    public void reportEvents(List<TrackEvent> events, Callback<EventReportResult> callback) {
        try {
            DeviceProfile profile = effectiveDeviceProfile();
            enqueue(
                buildPost(configuration.deviceUrl("events"), buildEventsBody(events, profile)),
                this::parseEventReportResponse,
                callback
            );
        } catch (YanHuangException e) {
            deliverError(callback, e);
        }
    }

    private String resolveGroupCode(String groupCode) throws YanHuangException {
        String selected = groupCode != null ? groupCode : configuration.getGroupCode();
        if (selected == null || selected.trim().isEmpty()) {
            throw YanHuangException.invalidConfiguration("groupCode is required");
        }
        return selected.trim();
    }

    private static Request buildRequest(String url) {
        return new Request.Builder()
            .url(url)
            .get()
            .header("Accept", "application/json")
            .header("User-Agent", USER_AGENT)
            .build();
    }

    private static Request buildPost(String url, JSONObject body) {
        return new Request.Builder()
            .url(url)
            .post(RequestBody.create(body.toString(), JSON_MEDIA_TYPE))
            .header("Accept", "application/json")
            .header("User-Agent", USER_AGENT)
            .build();
    }

    private <T> T execute(Request request, ResponseParser<T> parser) throws YanHuangException {
        try (Response response = httpClient.newCall(request).execute()) {
            return parser.parse(response);
        } catch (IOException e) {
            throw YanHuangException.transport(JsonUtils.nonNullMessage(e));
        }
    }

    public ExperimentMetricResult reportExperimentMetric(ExperimentMetricInput input) throws YanHuangException {
        DeviceProfile profile = effectiveDeviceProfile();
        Request request = buildPost(configuration.experimentMetricUrl(input.getExperimentId()), buildExperimentMetricBody(input, profile));
        return execute(request, this::parseExperimentMetricResponse);
    }

    public void reportExperimentMetric(ExperimentMetricInput input, Callback<ExperimentMetricResult> callback) {
        try {
            DeviceProfile profile = effectiveDeviceProfile();
            enqueue(
                buildPost(configuration.experimentMetricUrl(input.getExperimentId()), buildExperimentMetricBody(input, profile)),
                this::parseExperimentMetricResponse,
                callback
            );
        } catch (YanHuangException e) {
            deliverError(callback, e);
        }
    }

    private JSONObject buildExperimentMetricBody(ExperimentMetricInput input, DeviceProfile profile) throws YanHuangException {
        if (input == null || input.getExperimentId() == null || input.getVariantId() == null || input.getMetricName() == null) {
            throw YanHuangException.invalidEvent("experiment metric input fields are required");
        }
        if (input.getMetricName().length() > 64 || input.getCount() < 1) {
            throw YanHuangException.invalidEvent("metric_name length and count are invalid");
        }
        JSONObject body = new JSONObject();
        putIfPresent(body, "project_id", configuration.getProjectId());
        putIfPresent(body, "app_key", configuration.getAppKey());
        putIfPresent(body, "package_name", configuration.getPackageName());
        putIfPresent(body, "device_id", profile.getDeviceId());
        putIfPresent(body, "variant_id", input.getVariantId());
        putIfPresent(body, "metric_name", input.getMetricName());
        putIfPresent(body, "report_id", input.getReportId());
        try {
            body.put("value", input.getValue());
            body.put("count", input.getCount());
            if (input.getReportedAtMillis() != null) {
                body.put("reported_at", formatIso8601(input.getReportedAtMillis()));
            }
            if (!input.getMetadata().isEmpty()) {
                JSONObject metadata = new JSONObject();
                for (Map.Entry<String, Object> entry : input.getMetadata().entrySet()) {
                    metadata.put(entry.getKey(), JSONObject.wrap(entry.getValue()));
                }
                body.put("metadata", metadata);
            }
        } catch (JSONException e) {
            throw YanHuangException.invalidEvent("Unable to serialize metric: " + JsonUtils.nonNullMessage(e));
        }
        return body;
    }

    private ExperimentMetricResult parseExperimentMetricResponse(Response response) throws IOException, YanHuangException {
        String body = response.body() != null ? response.body().string() : "";
        JSONObject envelope = validateEnvelope(response.code(), body);
        JSONObject data = envelope.optJSONObject("data");
        if (data == null) {
            throw YanHuangException.decoding("missing data field");
        }
        return ExperimentMetricResult.fromJson(data);
    }

    private JSONObject buildRegisterBody(boolean consent, DeviceProfile profile) {
        JSONObject body = new JSONObject();
        putIfPresent(body, "app_key", configuration.getAppKey());
        putIfPresent(body, "package_name", configuration.getPackageName());
        putIfPresent(body, "device_id", profile.getDeviceId());
        putIfPresent(body, "manufacturer", profile.getManufacturer());
        putIfPresent(body, "brand", profile.getBrand());
        putIfPresent(body, "model", profile.getModel());
        putIfPresent(body, "os", profile.getOs());
        putIfPresent(body, "os_version", profile.getOsVersion());
        putIfPresent(body, "rom_version", profile.getRomVersion());
        putIfPresent(body, "app_version", profile.getAppVersion());
        try {
            body.put("consent", consent);
        } catch (JSONException e) {
            throw new IllegalStateException("Unable to build device registration body", e);
        }
        return body;
    }

    private JSONObject buildHeartbeatBody(DeviceProfile profile) {
        JSONObject body = new JSONObject();
        putIfPresent(body, "app_key", configuration.getAppKey());
        putIfPresent(body, "package_name", configuration.getPackageName());
        putIfPresent(body, "device_id", profile.getDeviceId());
        return body;
    }

    private JSONObject buildEventsBody(List<TrackEvent> events, DeviceProfile profile) throws YanHuangException {
        if (events == null || events.isEmpty()) {
            throw YanHuangException.invalidEvent("events must not be empty");
        }
        if (events.size() > MAX_EVENTS_PER_BATCH) {
            throw YanHuangException.invalidEvent("events must contain no more than " + MAX_EVENTS_PER_BATCH + " items");
        }
        JSONArray eventArray = new JSONArray();
        for (int index = 0; index < events.size(); index++) {
            eventArray.put(buildEventJson(events.get(index), index));
        }
        JSONObject body = new JSONObject();
        putIfPresent(body, "app_key", configuration.getAppKey());
        putIfPresent(body, "package_name", configuration.getPackageName());
        putIfPresent(body, "device_id", profile.getDeviceId());
        putIfPresent(body, "app_version", profile.getAppVersion());
        putIfPresent(body, "manufacturer", profile.getManufacturer());
        putIfPresent(body, "rom_version", profile.getRomVersion());
        try {
            body.put("events", eventArray);
        } catch (JSONException e) {
            throw YanHuangException.invalidEvent("Unable to serialize events: " + JsonUtils.nonNullMessage(e));
        }
        return body;
    }

    private static JSONObject buildEventJson(TrackEvent event, int index) throws YanHuangException {
        if (event == null) {
            throw YanHuangException.invalidEvent("event at index " + index + " is null");
        }
        if (event.getName() == null || !EVENT_NAME_PATTERN.matcher(event.getName()).matches()) {
            throw YanHuangException.invalidEvent("invalid event_name at index " + index);
        }
        if (event.getEventId() != null && event.getEventId().length() > 128) {
            throw YanHuangException.invalidEvent("event_id must be no longer than 128 characters at index " + index);
        }
        if (event.getProperties().size() > MAX_PROPERTIES_PER_EVENT) {
            throw YanHuangException.invalidEvent(
                "properties must contain no more than " + MAX_PROPERTIES_PER_EVENT + " keys at index " + index
            );
        }
        JSONObject properties = new JSONObject();
        for (Map.Entry<String, Object> entry : event.getProperties().entrySet()) {
            String key = entry.getKey();
            if (key == null || key.isEmpty() || key.length() > 128) {
                throw YanHuangException.invalidEvent(
                    "property key length must be between 1 and 128 at index " + index
                );
            }
            Object wrapped = wrapJsonValue(entry.getValue());
            String jsonLiteral = jsonLiteral(entry.getValue(), wrapped);
            if (jsonLiteral.getBytes(StandardCharsets.UTF_8).length > MAX_EVENT_VALUE_BYTES) {
                throw YanHuangException.eventValueTooLarge(
                    "property value for " + key + " exceeds " + MAX_EVENT_VALUE_BYTES + " bytes"
                );
            }
            try {
                properties.put(key, wrapped);
            } catch (JSONException e) {
                throw YanHuangException.invalidEvent("Unable to serialize property " + key);
            }
        }
        JSONObject object = new JSONObject();
        try {
            if (event.getEventId() != null && !event.getEventId().trim().isEmpty()) {
                object.put("event_id", event.getEventId().trim());
            }
            object.put("event_name", event.getName());
            if (event.getEventTimeMillis() != null) {
                object.put("event_time", formatIso8601(event.getEventTimeMillis()));
            }
            object.put("properties", properties);
        } catch (JSONException e) {
            throw YanHuangException.invalidEvent("Unable to serialize event at index " + index);
        }
        return object;
    }

    private static Object wrapJsonValue(Object value) {
        return value == null ? JSONObject.NULL : JSONObject.wrap(value);
    }

    private static String jsonLiteral(Object value, Object wrapped) {
        if (value == null) {
            return "null";
        }
        if (value instanceof String) {
            return JSONObject.quote((String) value);
        }
        if (wrapped == JSONObject.NULL) {
            return "null";
        }
        return wrapped.toString();
    }

    private static String formatIso8601(long epochMillis) {
        SimpleDateFormat formatter = new SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss.SSS'Z'");
        formatter.setTimeZone(java.util.TimeZone.getTimeZone("UTC"));
        return formatter.format(new Date(epochMillis));
    }

    private static void putIfPresent(JSONObject object, String key, String value) {
        if (value != null && !value.isEmpty()) {
            try {
                object.putOpt(key, value);
            } catch (JSONException ignored) {
            }
        }
    }

    private DeviceResponse parseDeviceResponse(Response response) throws IOException, YanHuangException {
        String body = response.body() != null ? response.body().string() : "";
        JSONObject envelope = validateEnvelope(response.code(), body);
        JSONObject data = envelope.optJSONObject("data");
        if (data == null) {
            throw YanHuangException.decoding("missing data field");
        }
        return DeviceResponse.fromJson(data);
    }

    private EventReportResult parseEventReportResponse(Response response) throws IOException, YanHuangException {
        String body = response.body() != null ? response.body().string() : "";
        JSONObject envelope = validateEnvelope(response.code(), body);
        JSONObject data = envelope.optJSONObject("data");
        if (data == null) {
            throw YanHuangException.decoding("missing data field");
        }
        return EventReportResult.fromJson(data);
    }

    private <T> void enqueue(Request request, ResponseParser<T> parser, Callback<T> callback) {
        if (callback == null) {
            throw new IllegalArgumentException("callback == null");
        }
        httpClient.newCall(request).enqueue(new okhttp3.Callback() {
            @Override
            public void onFailure(okhttp3.Call call, IOException e) {
                deliverError(callback, YanHuangException.transport(JsonUtils.nonNullMessage(e)));
            }

            @Override
            public void onResponse(okhttp3.Call call, Response response) {
                try (Response closable = response) {
                    T result = parser.parse(closable);
                    deliverSuccess(callback, result);
                } catch (YanHuangException e) {
                    deliverError(callback, e);
                } catch (IOException e) {
                    deliverError(callback, YanHuangException.transport(JsonUtils.nonNullMessage(e)));
                }
            }
        });
    }

    private <T> void deliverSuccess(Callback<T> callback, T result) {
        callbackExecutor.execute(() -> callback.onSuccess(result));
    }

    private void deliverError(Callback<?> callback, YanHuangException error) {
        callbackExecutor.execute(() -> callback.onError(error));
    }

    private ConfigSnapshot parseConfigResponse(Response response) throws IOException, YanHuangException {
        String body = response.body() != null ? response.body().string() : "";
        JSONObject envelope = validateEnvelope(response.code(), body);
        JSONObject data = envelope.optJSONObject("data");
        if (data == null) {
            throw YanHuangException.decoding("missing data field");
        }
        try {
            return new ConfigSnapshot(JsonUtils.parseConfigs(data), data.optInt("version", 0));
        } catch (JSONException e) {
            throw YanHuangException.decoding(JsonUtils.nonNullMessage(e));
        }
    }

    private GroupConfigSnapshot parseGroupResponse(Response response) throws IOException, YanHuangException {
        String body = response.body() != null ? response.body().string() : "";
        JSONObject envelope = validateEnvelope(response.code(), body);
        JSONObject data = envelope.optJSONObject("data");
        if (data == null) {
            throw YanHuangException.decoding("missing data field");
        }
        try {
            ExperimentInfo experiment = null;
            JSONObject experimentJson = data.optJSONObject("experiment");
            if (experimentJson != null) {
                experiment = ExperimentInfo.fromJson(experimentJson);
            }
            return new GroupConfigSnapshot(
                data.optString("config_group", ""),
                JsonUtils.parseConfigs(data),
                experiment,
                data.optInt("version", 0)
            );
        } catch (JSONException e) {
            throw YanHuangException.decoding(JsonUtils.nonNullMessage(e));
        }
    }

    private static JSONObject validateEnvelope(int statusCode, String body) throws YanHuangException {
        JSONObject json = null;
        if (!body.isEmpty()) {
            try {
                json = new JSONObject(body);
            } catch (JSONException ignored) {
                json = null;
            }
        }
        if (statusCode < 200 || statusCode >= 300) {
            String message = json != null ? JsonUtils.optNullableString(json, "error") : null;
            if (message == null || message.isEmpty()) {
                message = body;
            }
            throw YanHuangException.httpStatus(statusCode, message);
        }
        if (json == null) {
            throw YanHuangException.decoding(body.isEmpty() ? "empty response body" : "invalid JSON body");
        }
        String error = JsonUtils.optNullableString(json, "error");
        if (error != null && !error.isEmpty()) {
            throw YanHuangException.apiError(optionalCode(json), error);
        }
        Integer code = optionalCode(json);
        if (code != null && code != 0) {
            throw YanHuangException.apiError(code, "request failed");
        }
        return json;
    }

    private static Integer optionalCode(JSONObject json) {
        if (!json.has("code") || json.isNull("code")) {
            return null;
        }
        Object rawCode = json.opt("code");
        if (rawCode instanceof Number) {
            return ((Number) rawCode).intValue();
        }
        if (rawCode instanceof String) {
            try {
                return Integer.valueOf((String) rawCode);
            } catch (NumberFormatException ignored) {
                return null;
            }
        }
        return null;
    }
}
