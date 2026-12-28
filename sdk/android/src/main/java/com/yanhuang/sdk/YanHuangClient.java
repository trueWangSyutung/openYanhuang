package com.yanhuang.sdk;

import java.io.IOException;
import java.util.concurrent.Executor;
import java.util.concurrent.TimeUnit;
import okhttp3.OkHttpClient;
import okhttp3.Request;
import okhttp3.Response;
import org.json.JSONException;
import org.json.JSONObject;

public final class YanHuangClient {
    private static final String USER_AGENT = "YanHuangSDK-Android/0.1.0";

    public interface Callback<T> {
        void onSuccess(T result);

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
        Request request = buildRequest(configuration.projectConfigUrl());
        try (Response response = httpClient.newCall(request).execute()) {
            return parseConfigResponse(response);
        } catch (IOException e) {
            throw YanHuangException.transport(JsonUtils.nonNullMessage(e));
        }
    }

    public void fetchConfig(Callback<ConfigSnapshot> callback) {
        enqueue(buildRequest(configuration.projectConfigUrl()), this::parseConfigResponse, callback);
    }

    public GroupConfigSnapshot fetchGroupConfig() throws YanHuangException {
        return fetchGroupConfig(configuration.getGroupCode());
    }

    public GroupConfigSnapshot fetchGroupConfig(String groupCode) throws YanHuangException {
        String selectedGroup = resolveGroupCode(groupCode);
        Request request = buildRequest(configuration.configUrl(selectedGroup));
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
        try {
            selectedGroup = resolveGroupCode(groupCode);
        } catch (YanHuangException e) {
            deliverError(callback, e);
            return;
        }
        enqueue(
            buildRequest(configuration.configUrl(selectedGroup)),
            this::parseGroupResponse,
            callback
        );
    }

    public ConfigUpdateSubscription observeConfigUpdates(
        String token,
        ConfigUpdateListener listener
    ) throws YanHuangException {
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
