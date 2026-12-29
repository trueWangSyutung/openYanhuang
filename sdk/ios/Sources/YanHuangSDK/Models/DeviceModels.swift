import Foundation

public struct Device: Decodable, Equatable {
    public let id: String
    public let projectID: String
    public let environment: String
    public let deviceID: String
    public let appID: String
    public let brand: String?
    public let model: String?
    public let os: String?
    public let osVersion: String?
    public let appVersion: String?
    public let status: String
    public let consentGranted: Bool
    public let firstSeenAt: Date
    public let lastSeenAt: Date?
    public let eventCount: Int
    public let online: Bool

    enum CodingKeys: String, CodingKey {
        case id
        case projectID = "project_id"
        case environment
        case deviceID = "device_id"
        case appID = "app_id"
        case brand
        case model
        case os
        case osVersion = "os_version"
        case appVersion = "app_version"
        case status
        case consentGranted = "consent_granted"
        case firstSeenAt = "first_seen_at"
        case lastSeenAt = "last_seen_at"
        case eventCount = "event_count"
        case online
    }
}

struct DeviceRegisterRequest: Encodable {
    let appKey: String
    let packageName: String
    let deviceID: String
    let manufacturer: String?
    let brand: String?
    let model: String?
    let os: String?
    let osVersion: String?
    let romVersion: String?
    let appVersion: String?
    let consent: Bool

    enum CodingKeys: String, CodingKey {
        case appKey = "app_key"
        case packageName = "package_name"
        case deviceID = "device_id"
        case manufacturer
        case brand
        case model
        case os
        case osVersion = "os_version"
        case romVersion = "rom_version"
        case appVersion = "app_version"
        case consent
    }
}

struct DeviceHeartbeatRequest: Encodable {
    let appKey: String
    let packageName: String
    let deviceID: String

    enum CodingKeys: String, CodingKey {
        case appKey = "app_key"
        case packageName = "package_name"
        case deviceID = "device_id"
    }
}
