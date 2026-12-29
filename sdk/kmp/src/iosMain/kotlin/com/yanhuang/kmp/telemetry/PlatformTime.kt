package com.yanhuang.kmp.telemetry

import platform.Foundation.localTimeZone
import platform.Foundation.NSDate
import platform.Foundation.NSDateFormatter
import platform.Foundation.NSLocale
import platform.Foundation.NSTimeZone
import platform.Foundation.NSUUID
import platform.Foundation.timeZoneWithName

actual fun defaultEventId(): String = NSUUID().UUIDString().replace("-", "")

actual fun currentUtcIso8601(): String {
    val formatter = NSDateFormatter().apply {
        dateFormat = "yyyy-MM-dd'T'HH:mm:ss.SSS'Z'"
        timeZone = with(NSTimeZone.Companion) {
            timeZoneWithName("UTC") ?: localTimeZone
        }
        locale = NSLocale("en_US_POSIX")
    }
    return formatter.stringFromDate(NSDate())
}
