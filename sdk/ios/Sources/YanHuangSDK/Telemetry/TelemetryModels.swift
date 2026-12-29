import Foundation

public struct TrackEvent: Equatable {
    public let eventID: String?
    public let name: String
    public let date: Date?
    public let properties: [String: JSONValue]

    public init(
        eventID: String? = nil,
        name: String,
        date: Date? = nil,
        properties: [String: JSONValue] = [:]
    ) {
        self.eventID = eventID
        self.name = name
        self.date = date
        self.properties = properties
    }
}

struct TrackEventPayload: Encodable {
    let eventID: String?
    let eventName: String
    let eventTime: String?
    let properties: [String: JSONValue]

    enum CodingKeys: String, CodingKey {
        case eventID = "event_id"
        case eventName = "event_name"
        case eventTime = "event_time"
        case properties
    }
}

struct EventReportRequest: Encodable {
    let appKey: String
    let packageName: String
    let deviceID: String
    let appVersion: String?
    let manufacturer: String?
    let romVersion: String?
    let events: [TrackEventPayload]

    enum CodingKeys: String, CodingKey {
        case appKey = "app_key"
        case packageName = "package_name"
        case deviceID = "device_id"
        case appVersion = "app_version"
        case manufacturer
        case romVersion = "rom_version"
        case events
    }
}

public struct EventReportResult: Decodable, Equatable {
    public let accepted: Int
    public let duplicate: Int
}

struct ExperimentMetricRequest: Encodable {
    let projectID: String
    let appKey: String
    let packageName: String
    let deviceID: String?
    let variantID: String
    let metricName: String
    let value: Double
    let count: Int
    let reportID: String?
    let reportedAt: String?
    let metadata: [String: JSONValue]?

    enum CodingKeys: String, CodingKey {
        case projectID = "project_id"
        case appKey = "app_key"
        case packageName = "package_name"
        case deviceID = "device_id"
        case variantID = "variant_id"
        case metricName = "metric_name"
        case value
        case count
        case reportID = "report_id"
        case reportedAt = "reported_at"
        case metadata
    }
}

public struct ExperimentMetricResult: Decodable, Equatable {
    public let id: String
    public let reportID: String
    public let experimentID: String
    public let variantID: String
    public let metricName: String
    public let value: Double
    public let count: Int
    public let reportedAt: Date

    enum CodingKeys: String, CodingKey {
        case id
        case reportID = "report_id"
        case experimentID = "experiment_id"
        case variantID = "variant_id"
        case metricName = "metric_name"
        case value
        case count
        case reportedAt = "reported_at"
    }
}
