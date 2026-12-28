package com.yanhuang.sdk.demo;

import android.app.Activity;
import android.content.Context;
import android.content.SharedPreferences;
import android.os.Bundle;
import android.text.TextUtils;
import android.view.View;
import android.widget.Button;
import android.widget.EditText;
import android.widget.TextView;
import com.yanhuang.sdk.YanHuangClient;
import com.yanhuang.sdk.YanHuangConfiguration;
import com.yanhuang.sdk.YanHuangException;
import com.yanhuang.sdk.model.ConfigSnapshot;
import com.yanhuang.sdk.model.DeviceProfile;
import com.yanhuang.sdk.model.DeviceResponse;
import com.yanhuang.sdk.model.EventReportResult;
import com.yanhuang.sdk.model.ExperimentMetricInput;
import com.yanhuang.sdk.model.ExperimentMetricResult;
import com.yanhuang.sdk.model.GroupConfigSnapshot;
import com.yanhuang.sdk.model.TrackEvent;
import java.util.Collections;
import java.util.Date;
import java.util.LinkedHashMap;
import java.util.Map;
import java.text.SimpleDateFormat;
import java.util.Locale;
import java.util.TimeZone;

public final class MainActivity extends Activity {
    private final SimpleDateFormat logTime = new SimpleDateFormat("HH:mm:ss", Locale.getDefault());
    private EditText serverUrl;
    private EditText projectId;
    private EditText environment;
    private EditText groupCode;
    private EditText appKey;
    private EditText packageName;
    private EditText deviceId;
    private TextView output;
    private SharedPreferences preferences;
    private YanHuangClient client;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        setContentView(R.layout.activity_main);
        preferences = getSharedPreferences("yanhuang_demo", Context.MODE_PRIVATE);

        bindViews();
        restore();
        bindActions();
        append("SDK Demo 已就绪。先完成隐私授权。");
    }

    @Override
    protected void onPause() {
        super.onPause();
        preferences.edit()
            .putString("server_url", text(serverUrl))
            .putString("project_id", text(projectId))
            .putString("environment", text(environment))
            .putString("group_code", text(groupCode))
            .putString("app_key", text(appKey))
            .putString("package_name", text(packageName))
            .putString("device_id", text(deviceId))
            .apply();
    }

    private void bindViews() {
        serverUrl = findViewById(R.id.server_url);
        projectId = findViewById(R.id.project_id);
        environment = findViewById(R.id.environment);
        groupCode = findViewById(R.id.group_code);
        appKey = findViewById(R.id.app_key);
        packageName = findViewById(R.id.package_name);
        deviceId = findViewById(R.id.device_id);
        output = findViewById(R.id.output);
    }

    private void restore() {
        serverUrl.setText(preferences.getString("server_url", BuildConfig.SERVER_URL));
        projectId.setText(preferences.getString("project_id", BuildConfig.PROJECT_ID));
        environment.setText(preferences.getString("environment", BuildConfig.ENVIRONMENT));
        groupCode.setText(preferences.getString("group_code", BuildConfig.GROUP_CODE));
        appKey.setText(preferences.getString("app_key", BuildConfig.APP_KEY));
        packageName.setText(preferences.getString("package_name", BuildConfig.PACKAGE_NAME));
        deviceId.setText(preferences.getString("device_id", ""));
    }

    private void bindActions() {
        findViewById(R.id.authorize).setOnClickListener(this::onAuthorize);
        findViewById(R.id.fetch).setOnClickListener(view -> runSdk("fetchConfig", this::fetchConfig));
        findViewById(R.id.group).setOnClickListener(view -> runSdk("fetchGroupConfig", this::fetchGroup));
        findViewById(R.id.register).setOnClickListener(view -> runSdk("registerDevice", this::registerDevice));
        findViewById(R.id.heartbeat).setOnClickListener(view -> runSdk("heartbeat", this::heartbeat));
        findViewById(R.id.track).setOnClickListener(view -> runSdk("reportEvents", this::reportEvents));
        findViewById(R.id.metric).setOnClickListener(view -> runSdk("reportMetric", this::reportMetric));
        findViewById(R.id.clear).setOnClickListener(view -> output.setText(""));
    }

    private void onAuthorize(View view) {
        if (client != null && client.isPrivacyAgreed()) {
            append("隐私授权已完成");
            return;
        }
        if (!buildClient()) {
            return;
        }
        try {
            client.setPrivacy(this, true, "demo-2026-12");
            append("隐私授权已确认；品牌、型号、系统和应用版本将在每次请求时实时采集。");
        } catch (YanHuangException e) {
            append("授权失败: " + e.getMessage());
        }
    }

    private boolean buildClient() {
        try {
            if (TextUtils.isEmpty(text(serverUrl)) || TextUtils.isEmpty(text(projectId))
                || TextUtils.isEmpty(text(environment)) || TextUtils.isEmpty(text(appKey))
                || TextUtils.isEmpty(text(packageName))) {
                append("请填写 Server URL、Project ID、Environment、App Key 和 Package Name");
                return false;
            }
            DeviceProfile profile = TextUtils.isEmpty(text(deviceId))
                ? DeviceProfile.fromContext(this)
                : DeviceProfile.builder(text(deviceId))
                    .brand(android.os.Build.BRAND)
                    .model(android.os.Build.MODEL)
                    .os("Android")
                    .osVersion(android.os.Build.VERSION.RELEASE)
                    .appVersion("0.2.0")
                    .build();
            YanHuangConfiguration configuration = YanHuangConfiguration.builder(
                text(serverUrl).trim(), text(projectId).trim(), text(environment).trim(),
                text(appKey).trim(), text(packageName).trim(), profile
            ).groupCode(text(groupCode).trim()).build();
            client = new YanHuangClient(configuration);
            return true;
        } catch (YanHuangException e) {
            append("配置失败: " + e.getMessage());
            return false;
        }
    }

    private void runSdk(String action, SdkCall call) {
        if (client == null && !buildClient()) return;
        if (!client.isPrivacyAgreed()) {
            append(action + " 已阻止：请先点击“授权”");
            return;
        }
        new Thread(() -> {
            try {
                append(action + " OK: " + call.execute());
            } catch (YanHuangException e) {
                append(action + " FAIL [" + e.getKind() + "]: " + e.getMessage());
            } catch (Exception e) {
                append(action + " UNEXPECTED: " + e);
            }
        }).start();
    }

    private String fetchConfig() throws YanHuangException {
        ConfigSnapshot snapshot = client.fetchConfig();
        return "version=" + snapshot.getVersion() + ", items=" + snapshot.getConfigs().keySet();
    }

    private String fetchGroup() throws YanHuangException {
        GroupConfigSnapshot snapshot = client.fetchGroupConfig();
        String variant = snapshot.getExperiment() == null ? "" : ", variant=" + snapshot.getExperiment().getVariantId();
        return "group=" + snapshot.getGroupCode() + ", items=" + snapshot.getConfigs().keySet() + variant;
    }

    private String registerDevice() throws YanHuangException {
        DeviceResponse device = client.registerDevice(true);
        return device.getDeviceId() + " status=" + device.getStatus();
    }

    private String heartbeat() throws YanHuangException {
        DeviceResponse device = client.heartbeat();
        return "online=" + device.isOnline() + ", lastSeen=" + device.getLastSeenAt();
    }

    private String reportEvents() throws YanHuangException {
        Map<String, Object> properties = new LinkedHashMap<>();
        properties.put("demo_version", "0.2.0");
        properties.put("timestamp", new Date().getTime());
        properties.put("screen", "MainActivity");
        TrackEvent event = TrackEvent.builder("demo.screen_view")
            .eventTimeMillis(System.currentTimeMillis())
            .properties(properties)
            .build();
        EventReportResult result = client.reportEvents(Collections.singletonList(event));
        return "accepted=" + result.getAccepted() + ", duplicate=" + result.getDuplicate();
    }

    private String reportMetric() throws YanHuangException {
        String experimentId = preferences.getString("last_experiment_id", "");
        String variantId = preferences.getString("last_variant_id", "");
        if (TextUtils.isEmpty(experimentId)) {
            experimentId = BuildConfig.EXPERIMENT_ID;
        }
        if (TextUtils.isEmpty(experimentId)) {
            throw YanHuangException.invalidEvent("Demo 配置中没有实验 ID");
        }
        if (TextUtils.isEmpty(variantId)) {
            GroupConfigSnapshot snapshot = client.fetchGroupConfig();
            if (snapshot.getExperiment() == null) {
                throw YanHuangException.invalidEvent("当前分组没有命中实验");
            }
            experimentId = snapshot.getExperiment().getId();
            variantId = snapshot.getExperiment().getVariantId();
            preferences.edit().putString("last_experiment_id", experimentId).putString("last_variant_id", variantId).apply();
        }
        ExperimentMetricResult result = client.reportExperimentMetric(
            ExperimentMetricInput.builder(experimentId, variantId, "demo_conversion", 1D)
                .count(1)
                .metadata("variant", variantId)
                .build()
        );
        return result.getMetricName() + " accepted id=" + result.getReportId();
    }

    private String text(EditText editText) {
        return editText.getText().toString();
    }

    private void append(String message) {
        runOnUiThread(() -> output.append("[" + logTime.format(new Date()) + "] " + message + "\n"));
    }

    private interface SdkCall {
        String execute() throws YanHuangException;
    }
}
