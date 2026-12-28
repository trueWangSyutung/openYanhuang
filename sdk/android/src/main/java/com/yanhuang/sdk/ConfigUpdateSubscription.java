package com.yanhuang.sdk;

import com.yanhuang.sdk.internal.JsonUtils;
import com.yanhuang.sdk.model.ConfigUpdatedEvent;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.Executor;
import java.util.concurrent.atomic.AtomicBoolean;
import okhttp3.OkHttpClient;
import okhttp3.Request;
import okhttp3.Response;
import okhttp3.WebSocket;
import okhttp3.WebSocketListener;
import okio.ByteString;
import org.json.JSONException;
import org.json.JSONObject;

public final class ConfigUpdateSubscription {
    private final WebSocket webSocket;
    private final YanHuangClient.ConfigUpdateListener listener;
    private final Executor callbackExecutor;
    private final AtomicBoolean cancelled = new AtomicBoolean(false);

    ConfigUpdateSubscription(
        OkHttpClient client,
        Request request,
        YanHuangClient.ConfigUpdateListener listener,
        Executor callbackExecutor
    ) {
        this.listener = listener;
        this.callbackExecutor = callbackExecutor;
        this.webSocket = client.newWebSocket(request, new WebSocketListener() {
            @Override
            public void onClosing(WebSocket socket, int code, String reason) {
                socket.close(1000, null);
            }

            @Override
            public void onClosed(WebSocket socket, int code, String reason) {
                if (cancelled.get()) {
                    return;
                }
                deliver(() -> listener.onClosed(code, reason));
            }

            @Override
            public void onMessage(WebSocket socket, String text) {
                handleMessage(text);
            }

            @Override
            public void onMessage(WebSocket socket, ByteString bytes) {
                handleMessage(bytes.string(StandardCharsets.UTF_8));
            }

            @Override
            public void onFailure(WebSocket socket, Throwable error, Response response) {
                if (cancelled.get()) {
                    return;
                }
                deliver(() -> listener.onError(
                    YanHuangException.transport(JsonUtils.nonNullMessage(error))
                ));
            }
        });
    }

    public void cancel() {
        if (cancelled.compareAndSet(false, true)) {
            webSocket.cancel();
        }
    }

    public boolean isCancelled() {
        return cancelled.get();
    }

    private void handleMessage(String text) {
        if (cancelled.get()) {
            return;
        }
        ConfigUpdatedEvent event;
        try {
            JSONObject json = new JSONObject(text);
            event = ConfigUpdatedEvent.fromJson(json);
        } catch (JSONException e) {
            deliver(() -> listener.onError(YanHuangException.decoding(JsonUtils.nonNullMessage(e))));
            return;
        } catch (YanHuangException e) {
            deliver(() -> listener.onError(e));
            return;
        }
        deliver(() -> listener.onEvent(event));
    }

    private void deliver(Runnable action) {
        callbackExecutor.execute(() -> {
            if (!cancelled.get()) {
                action.run();
            }
        });
    }
}
