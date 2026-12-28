package com.yanhuang.sdk;

public final class YanHuangException extends Exception {
    public enum Kind {
        INVALID_CONFIGURATION,
        INVALID_URL,
        INVALID_RESPONSE,
        HTTP_STATUS,
        API_ERROR,
        DECODING,
        TRANSPORT,
        INVALID_EVENT,
        EVENT_VALUE_TOO_LARGE,
        PRIVACY_NOT_AGREED
    }

    private final Kind kind;
    private final Integer statusCode;
    private final Integer apiCode;

    private YanHuangException(Kind kind, String message, Integer statusCode, Integer apiCode) {
        super(message);
        this.kind = kind;
        this.statusCode = statusCode;
        this.apiCode = apiCode;
    }

    public Kind getKind() {
        return kind;
    }

    public Integer getStatusCode() {
        return statusCode;
    }

    public Integer getApiCode() {
        return apiCode;
    }

    public static YanHuangException invalidConfiguration(String message) {
        return new YanHuangException(Kind.INVALID_CONFIGURATION, message, null, null);
    }

    public static YanHuangException invalidUrl() {
        return new YanHuangException(Kind.INVALID_URL, "Unable to build YanHuang request URL", null, null);
    }

    public static YanHuangException invalidResponse() {
        return new YanHuangException(Kind.INVALID_RESPONSE, "Invalid response from YanHuang server", null, null);
    }

    public static YanHuangException httpStatus(int statusCode, String message) {
        String detail = message != null && !message.isEmpty() ? ": " + message : "";
        return new YanHuangException(Kind.HTTP_STATUS, "YanHuang HTTP " + statusCode + detail, statusCode, null);
    }

    public static YanHuangException apiError(Integer apiCode, String message) {
        String prefix = apiCode != null ? "YanHuang API error " + apiCode : "YanHuang API error";
        return new YanHuangException(Kind.API_ERROR, prefix + ": " + message, null, apiCode);
    }

    public static YanHuangException decoding(String message) {
        return new YanHuangException(Kind.DECODING, "Failed to decode YanHuang response: " + message, null, null);
    }

    public static YanHuangException transport(String message) {
        return new YanHuangException(Kind.TRANSPORT, "YanHuang transport error: " + message, null, null);
    }

    public static YanHuangException invalidEvent(String message) {
        return new YanHuangException(Kind.INVALID_EVENT, "Invalid YanHuang track event: " + message, null, null);
    }

    public static YanHuangException eventValueTooLarge(String message) {
        return new YanHuangException(Kind.EVENT_VALUE_TOO_LARGE, "YanHuang event value too large: " + message, null, null);
    }

    public static YanHuangException privacyNotAgreed() {
        return new YanHuangException(
            Kind.PRIVACY_NOT_AGREED,
            "User privacy agreement is required before using YanHuang SDK",
            null,
            null
        );
    }
}
