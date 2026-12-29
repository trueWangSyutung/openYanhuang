import Foundation

public struct DeviceProfile: Equatable {
    public let deviceID: String
    public let manufacturer: String?
    public let brand: String?
    public let model: String?
    public let os: String?
    public let osVersion: String?
    public let romVersion: String?
    public let appVersion: String?

    public init(
        deviceID: String,
        manufacturer: String? = nil,
        brand: String? = nil,
        model: String? = nil,
        os: String? = nil,
        osVersion: String? = nil,
        romVersion: String? = nil,
        appVersion: String? = nil
    ) {
        self.deviceID = deviceID
        self.manufacturer = manufacturer
        self.brand = brand
        self.model = model
        self.os = os
        self.osVersion = osVersion
        self.romVersion = romVersion
        self.appVersion = appVersion
    }
}

public extension DeviceProfile {
    static func current(appVersion overrideAppVersion: String? = nil) -> DeviceProfile {
        let bundleVersion = overrideAppVersion ?? (Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String)

        #if canImport(UIKit)
        let device = UIDevice.current
        let systemName = device.systemName.lowercased()
        let detectedOS: String
        if systemName.contains("tv") {
            detectedOS = "tvOS"
        } else if systemName.contains("watch") {
            detectedOS = "watchOS"
        } else {
            detectedOS = "iOS"
        }
        return DeviceProfile(
            deviceID: device.identifierForVendor?.uuidString ?? UUID().uuidString,
            manufacturer: "Apple",
            brand: "Apple",
            model: device.model,
            os: detectedOS,
            osVersion: device.systemVersion,
            romVersion: nil,
            appVersion: bundleVersion
        )
        #else
        let version = ProcessInfo.processInfo.operatingSystemVersion
        return DeviceProfile(
            deviceID: Host.current().localizedName ?? UUID().uuidString,
            manufacturer: "Apple",
            brand: "Apple",
            model: "Mac",
            os: "macOS",
            osVersion: "\(version.majorVersion).\(version.minorVersion).\(version.patchVersion)",
            romVersion: nil,
            appVersion: bundleVersion
        )
        #endif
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
        try buildConfigURL(group: groupCode ?? self.groupCode, deviceProfile: deviceProfile)
    }

    public func configURL(deviceProfile: DeviceProfile, groupCode: String? = nil) throws -> URL {
        try buildConfigURL(group: groupCode ?? self.groupCode, deviceProfile: deviceProfile)
    }

    func projectConfigURL() throws -> URL {
        try buildConfigURL(group: nil, deviceProfile: deviceProfile)
    }

    func projectConfigURL(deviceProfile: DeviceProfile) throws -> URL {
        try buildConfigURL(group: nil, deviceProfile: deviceProfile)
    }

    private func buildConfigURL(group: String?, deviceProfile: DeviceProfile) throws -> URL {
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
        appendQueryItem(&queryItems, name: "device_manufacturer", value: deviceProfile.manufacturer)
        appendQueryItem(&queryItems, name: "device_brand", value: deviceProfile.brand)
        appendQueryItem(&queryItems, name: "device_model", value: deviceProfile.model)
        appendQueryItem(&queryItems, name: "device_os", value: deviceProfile.os)
        appendQueryItem(&queryItems, name: "device_os_version", value: deviceProfile.osVersion)
        appendQueryItem(&queryItems, name: "device_rom_version", value: deviceProfile.romVersion)
        appendQueryItem(&queryItems, name: "app_version", value: deviceProfile.appVersion)
        components.queryItems = queryItems

        guard let finalURL = components.url else {
            throw YanHuangError.invalidURL
        }
        return finalURL
    }

    public func experimentMetricURL(experimentID: String) throws -> URL {
        guard !experimentID.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else {
            throw YanHuangError.invalidConfiguration("experimentID is required")
        }
        var url = appendPath(to: baseURL, path: apiBasePath)
        url = appendPath(to: url, path: "metrics")
        url = appendPath(to: url, path: "experiments")
        url = appendPath(to: url, path: experimentID)
        url = appendPath(to: url, path: "reports")
        guard let finalURL = URLComponents(url: url, resolvingAgainstBaseURL: false)?.url else {
            throw YanHuangError.invalidURL
        }
        return finalURL
    }

    public func deviceURL(action: String) throws -> URL {
        guard !action.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else {
            throw YanHuangError.invalidConfiguration("action is required")
        }
        var url = appendPath(to: baseURL, path: apiBasePath)
        url = appendPath(to: url, path: "device")
        url = appendPath(to: url, path: projectID)
        url = appendPath(to: url, path: environment)
        url = appendPath(to: url, path: action)
        guard let finalURL = URLComponents(url: url, resolvingAgainstBaseURL: false)?.url else {
            throw YanHuangError.invalidURL
        }
        return finalURL
    }

    public func webSocketURL(token: String) throws -> URL {
        try webSocketURL(token: token, deviceProfile: deviceProfile)
    }

    public func webSocketURL(token: String, deviceProfile: DeviceProfile) throws -> URL {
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
