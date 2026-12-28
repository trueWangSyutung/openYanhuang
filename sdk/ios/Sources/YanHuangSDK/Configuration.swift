import Foundation

public struct DeviceProfile: Equatable {
    public let deviceID: String
    public let brand: String?
    public let model: String?
    public let os: String?
    public let osVersion: String?
    public let appVersion: String?

    public init(
        deviceID: String,
        brand: String? = nil,
        model: String? = nil,
        os: String? = nil,
        osVersion: String? = nil,
        appVersion: String? = nil
    ) {
        self.deviceID = deviceID
        self.brand = brand
        self.model = model
        self.os = os
        self.osVersion = osVersion
        self.appVersion = appVersion
    }
}

public struct YanHuangConfiguration {
    public let baseURL: URL
    public let projectID: String
    public let environment: String
    public let appKey: String
    public let packageName: String
    public let deviceProfile: DeviceProfile
    public let groupCode: String?
    public let apiBasePath: String
    public let timeout: TimeInterval

    public init(
        baseURL: URL,
        projectID: String,
        environment: String,
        appKey: String,
        packageName: String,
        deviceProfile: DeviceProfile,
        groupCode: String? = nil,
        apiBasePath: String = "/api/v1",
        timeout: TimeInterval = 10
    ) throws {
        guard let scheme = baseURL.scheme?.lowercased(), scheme == "http" || scheme == "https" else {
            throw YanHuangError.invalidConfiguration("baseURL must use http or https")
        }
        guard !projectID.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else {
            throw YanHuangError.invalidConfiguration("projectID is required")
        }
        guard !environment.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else {
            throw YanHuangError.invalidConfiguration("environment is required")
        }
        guard !appKey.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else {
            throw YanHuangError.invalidConfiguration("appKey is required")
        }
        guard !packageName.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else {
            throw YanHuangError.invalidConfiguration("packageName is required")
        }
        guard !deviceProfile.deviceID.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else {
            throw YanHuangError.invalidConfiguration("deviceProfile.deviceID is required")
        }
        let normalizedPath = apiBasePath.trimmingCharacters(in: CharacterSet(charactersIn: "/"))
        guard !normalizedPath.isEmpty else {
            throw YanHuangError.invalidConfiguration("apiBasePath is required")
        }
        guard timeout > 0 else {
            throw YanHuangError.invalidConfiguration("timeout must be greater than zero")
        }

        self.baseURL = baseURL
        self.projectID = projectID
        self.environment = environment
        self.appKey = appKey
        self.packageName = packageName
        self.deviceProfile = deviceProfile
        self.groupCode = groupCode
        self.apiBasePath = normalizedPath
        self.timeout = timeout
    }

    public func configURL(groupCode: String? = nil) throws -> URL {
        try buildConfigURL(group: groupCode ?? self.groupCode)
    }

    func projectConfigURL() throws -> URL {
        try buildConfigURL(group: nil)
    }

    private func buildConfigURL(group: String?) throws -> URL {
        var url = appendPath(to: baseURL, path: apiBasePath)
        url = appendPath(to: url, path: "configs")
        url = appendPath(to: url, path: projectID)
        url = appendPath(to: url, path: environment)
        if let group, !group.isEmpty {
            url = appendPath(to: url, path: group)
        }

        guard var components = URLComponents(url: url, resolvingAgainstBaseURL: false) else {
            throw YanHuangError.invalidURL
        }
        var queryItems = [
            URLQueryItem(name: "app_key", value: appKey),
            URLQueryItem(name: "package_name", value: packageName),
            URLQueryItem(name: "device_id", value: deviceProfile.deviceID),
        ]
        appendQueryItem(&queryItems, name: "device_brand", value: deviceProfile.brand)
        appendQueryItem(&queryItems, name: "device_model", value: deviceProfile.model)
        appendQueryItem(&queryItems, name: "device_os", value: deviceProfile.os)
        appendQueryItem(&queryItems, name: "device_os_version", value: deviceProfile.osVersion)
        appendQueryItem(&queryItems, name: "app_version", value: deviceProfile.appVersion)
        components.queryItems = queryItems

        guard let finalURL = components.url else {
            throw YanHuangError.invalidURL
        }
        return finalURL
    }

    public func webSocketURL(token: String) throws -> URL {
        guard !token.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else {
            throw YanHuangError.invalidConfiguration("token is required for WebSocket connection")
        }

        var url = appendPath(to: baseURL, path: apiBasePath)
        url = appendPath(to: url, path: "ws")
        url = appendPath(to: url, path: "configs")
        url = appendPath(to: url, path: projectID)
        url = appendPath(to: url, path: environment)

        guard var components = URLComponents(url: url, resolvingAgainstBaseURL: false) else {
            throw YanHuangError.invalidURL
        }
        components.scheme = baseURL.scheme?.lowercased() == "https" ? "wss" : "ws"
        components.queryItems = [URLQueryItem(name: "token", value: token)]

        guard let finalURL = components.url else {
            throw YanHuangError.invalidURL
        }
        return finalURL
    }

    private func appendPath(to url: URL, path: String) -> URL {
        var result = url
        for component in path.split(separator: "/") {
            result.appendPathComponent(String(component))
        }
        return result
    }

    private func appendQueryItem(_ items: inout [URLQueryItem], name: String, value: String?) {
        guard let value, !value.isEmpty else { return }
        items.append(URLQueryItem(name: name, value: value))
    }
}
