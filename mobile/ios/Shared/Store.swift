import Foundation

/// The App Group the app, its widget and its share extension share: the widget reads today's five from it, the share
/// extension leaves a shared page in it for the app. `group.app.open-todo.read` on every target's entitlements.
enum Store {
    static let group = "group.app.open-todo.read"

    /// The group's folder; the app's own folder when the group is missing (a build signed without it), so nothing
    /// crashes, the widget and the share extension just see nothing.
    static var folder: URL {
        FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: group)
            ?? FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
    }

    static func read(_ name: String) -> Data? { try? Data(contentsOf: folder.appendingPathComponent(name)) }

    static func write(_ data: Data, _ name: String) {
        try? FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        try? data.write(to: folder.appendingPathComponent(name), options: [.atomic, .completeFileProtectionUntilFirstUserAuthentication])
    }

    static func remove(_ name: String) { try? FileManager.default.removeItem(at: folder.appendingPathComponent(name)) }
}
