// swift-tools-version:5.9
import PackageDescription

let package = Package(
    name: "YanHuangSDK",
    platforms: [
        .iOS(.v13),
        .macOS(.v10_15),
    ],
    products: [
        .library(name: "YanHuangSDK", targets: ["YanHuangSDK"]),
    ],
    targets: [
        .target(
            name: "YanHuangSDK",
            path: "Sources/YanHuangSDK"
        ),
        .testTarget(
            name: "YanHuangSDKTests",
            dependencies: ["YanHuangSDK"],
            path: "Tests/YanHuangSDKTests"
        ),
    ]
)
