package com.yanhuang.sdk;

import com.yanhuang.sdk.model.DeviceProfile;
import okhttp3.HttpUrl;

public final class YanHuangConfiguration {
    public static final String DEFAULT_API_BASE_PATH = "/api/v1";
    public static final long DEFAULT_TIMEOUT_MILLIS = 10_000L;

    private final String baseUrl;
    private final String projectId;
    private final String environment;
    private final String appKey;
    private final String packageName;
    private final DeviceProfile deviceProfile;
    private final String groupCode;
    private final String apiBasePath;
    private final long timeoutMillis;

    private YanHuangConfiguration(
        String baseUrl,
        String projectId,
        String environment,
        String appKey,
        String packageName,
        DeviceProfile deviceProfile,
        String groupCode,
        String apiBasePath,
        long timeoutMillis
    ) {
        this.baseUrl = baseUrl;
        this.projectId = projectId;
        this.environment = environment;
        this.appKey = appKey;
        this.packageName = packageName;
        this.deviceProfile = deviceProfile;
        this.groupCode = groupCode;
        this.apiBasePath = apiBasePath;
        this.timeoutMillis = timeoutMillis;
    }

    public static Builder builder(
        String baseUrl,
        String projectId,
        String environment,
        String appKey,
        String packageName,
        DeviceProfile deviceProfile
    ) {
        return new Builder(baseUrl, projectId, environment, appKey, packageName, deviceProfile);
    }

    public String getBaseUrl() {
        return baseUrl;
    }

    public String getProjectId() {
        return projectId;
    }

    public String getEnvironment() {
        return environment;
    }

    public String getAppKey() {
        return appKey;
    }

    public String getPackageName() {
        return packageName;
    }

    public DeviceProfile getDeviceProfile() {
        return deviceProfile;
    }

    public String getGroupCode() {
        return groupCode;
    }

    public String getApiBasePath() {
        return apiBasePath;
    }

    public long getTimeoutMillis() {
        return timeoutMillis;
    }

    public String configUrl() {
        return buildConfigUrl(groupCode, deviceProfile);
    }

    public String configUrl(DeviceProfile deviceProfile) {
        return buildConfigUrl(groupCode, deviceProfile);
    }

    public String configUrl(String groupCode) {
        return buildConfigUrl(groupCode, deviceProfile);
    }

    public String configUrl(String groupCode, DeviceProfile deviceProfile) {
        return buildConfigUrl(groupCode, deviceProfile);
    }

    String projectConfigUrl() {
        return buildConfigUrl(null, deviceProfile);
    }

    String projectConfigUrl(DeviceProfile deviceProfile) {
        return buildConfigUrl(null, deviceProfile);
    }

    private String buildConfigUrl(String groupCode, DeviceProfile profile) {
        HttpUrl.Builder url = baseHttpUrl().newBuilder();
        appendBasePath(url);
        url.addPathSegment("configs");
        url.addPathSegment(projectId);
        url.addPathSegment(environment);
        if (groupCode != null && !groupCode.isEmpty()) {
            url.addPathSegment(groupCode);
        }
        url.addQueryParameter("app_key", appKey);
        url.addQueryParameter("package_name", packageName);
        url.addQueryParameter("device_id", profile.getDeviceId());
        addQueryParameter(url, "device_manufacturer", profile.getManufacturer());
        addQueryParameter(url, "device_brand", profile.getBrand());
        addQueryParameter(url, "device_model", profile.getModel());
        addQueryParameter(url, "device_os", profile.getOs());
        addQueryParameter(url, "device_os_version", profile.getOsVersion());
        addQueryParameter(url, "device_rom_version", profile.getRomVersion());
        addQueryParameter(url, "app_version", profile.getAppVersion());
        return url.build().toString();
    }

    public String experimentMetricUrl(String experimentId) throws YanHuangException {
        if (experimentId == null || experimentId.trim().isEmpty()) {
            throw YanHuangException.invalidConfiguration("experimentId is required");
        }
        HttpUrl.Builder url = baseHttpUrl().newBuilder();
        appendBasePath(url);
        url.addPathSegment("metrics");
        url.addPathSegment("experiments");
        url.addPathSegment(experimentId.trim());
        url.addPathSegment("reports");
        return url.build().toString();
    }

    public String deviceUrl(String action) throws YanHuangException {
        if (action == null || action.trim().isEmpty()) {
            throw YanHuangException.invalidConfiguration("action is required");
        }
        HttpUrl.Builder url = baseHttpUrl().newBuilder();
        appendBasePath(url);
        url.addPathSegment("device");
        url.addPathSegment(projectId);
        url.addPathSegment(environment);
        url.addPathSegment(action.trim());
        return url.build().toString();
    }

    public String webSocketUrl(String token) throws YanHuangException {
        if (token == null || token.trim().isEmpty()) {
            throw YanHuangException.invalidConfiguration("token is required for WebSocket connection");
        }
        HttpUrl.Builder url = baseHttpUrl().newBuilder();
        appendBasePath(url);
        url.addPathSegment("ws");
        url.addPathSegment("configs");
        url.addPathSegment(projectId);
        url.addPathSegment(environment);
        url.addQueryParameter("token", token);
        String httpUrl = url.build().toString();
        if (httpUrl.startsWith("https://")) {
            return "wss://" + httpUrl.substring("https://".length());
        }
        return "ws://" + httpUrl.substring("http://".length());
    }

    private HttpUrl baseHttpUrl() {
        HttpUrl parsed = HttpUrl.parse(baseUrl);
        if (parsed == null) {
            throw new IllegalStateException("baseUrl was not validated");
        }
        return parsed;
    }

    private void appendBasePath(HttpUrl.Builder url) {
        for (String segment : apiBasePath.split("/")) {
            if (!segment.isEmpty()) {
                url.addPathSegment(segment);
            }
        }
    }

    private static void addQueryParameter(HttpUrl.Builder url, String name, String value) {
        if (value != null && !value.isEmpty()) {
            url.addQueryParameter(name, value);
        }
    }

    private static String requireNonBlank(String value, String fieldName) throws YanHuangException {
        if (value == null || value.trim().isEmpty()) {
            throw YanHuangException.invalidConfiguration(fieldName + " is required");
        }
        return value.trim();
    }

    public static final class Builder {
        private final String baseUrlInput;
        private final String projectIdInput;
        private final String environmentInput;
        private final String appKeyInput;
        private final String packageNameInput;
        private final DeviceProfile deviceProfileInput;
        private String groupCode;
        private String apiBasePath = DEFAULT_API_BASE_PATH;
        private long timeoutMillis = DEFAULT_TIMEOUT_MILLIS;

        private Builder(
            String baseUrl,
            String projectId,
            String environment,
            String appKey,
            String packageName,
            DeviceProfile deviceProfile
        ) {
            this.baseUrlInput = baseUrl;
            this.projectIdInput = projectId;
            this.environmentInput = environment;
            this.appKeyInput = appKey;
            this.packageNameInput = packageName;
            this.deviceProfileInput = deviceProfile;
        }

        public Builder groupCode(String groupCode) {
            this.groupCode = groupCode;
            return this;
        }

        public Builder apiBasePath(String apiBasePath) {
            this.apiBasePath = apiBasePath;
            return this;
        }

        public Builder timeoutMillis(long timeoutMillis) {
            this.timeoutMillis = timeoutMillis;
            return this;
        }

        public YanHuangConfiguration build() throws YanHuangException {
            if (baseUrlInput == null || baseUrlInput.trim().isEmpty()) {
                throw YanHuangException.invalidConfiguration("baseUrl is required");
            }
            HttpUrl parsed;
            try {
                parsed = HttpUrl.parse(baseUrlInput.trim());
            } catch (IllegalArgumentException e) {
                throw YanHuangException.invalidConfiguration("baseUrl is invalid");
            }
            if (parsed == null) {
                throw YanHuangException.invalidConfiguration("baseUrl is invalid");
            }
            String scheme = parsed.scheme();
            if (!"http".equals(scheme) && !"https".equals(scheme)) {
                throw YanHuangException.invalidConfiguration("baseUrl must use http or https");
            }
            if (parsed.query() != null || parsed.fragment() != null) {
                throw YanHuangException.invalidConfiguration("baseUrl must not include query or fragment");
            }
            String normalizedBase = parsed.toString();
            while (normalizedBase.endsWith("/")) {
                normalizedBase = normalizedBase.substring(0, normalizedBase.length() - 1);
            }

            if (deviceProfileInput == null) {
                throw YanHuangException.invalidConfiguration("deviceProfile is required");
            }
            String normalizedApiBase = apiBasePath == null ? "" : apiBasePath.trim();
            while (normalizedApiBase.startsWith("/")) {
                normalizedApiBase = normalizedApiBase.substring(1);
            }
            while (normalizedApiBase.endsWith("/")) {
                normalizedApiBase = normalizedApiBase.substring(0, normalizedApiBase.length() - 1);
            }
            if (normalizedApiBase.isEmpty()) {
                throw YanHuangException.invalidConfiguration("apiBasePath is required");
            }
            if (timeoutMillis <= 0) {
                throw YanHuangException.invalidConfiguration("timeoutMillis must be greater than zero");
            }

            String projectId = requireNonBlank(projectIdInput, "projectId");
            String environment = requireNonBlank(environmentInput, "environment");
            String appKey = requireNonBlank(appKeyInput, "appKey");
            String packageName = requireNonBlank(packageNameInput, "packageName");
            requireNonBlank(deviceProfileInput.getDeviceId(), "deviceProfile.deviceId");
            String normalizedGroup = groupCode != null && !groupCode.trim().isEmpty() ? groupCode.trim() : null;

            return new YanHuangConfiguration(
                normalizedBase,
                projectId,
                environment,
                appKey,
                packageName,
                deviceProfileInput,
                normalizedGroup,
                normalizedApiBase,
                timeoutMillis
            );
        }
    }
}
