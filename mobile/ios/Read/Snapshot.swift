import Foundation
import WebKit

/// What the app last showed, kept so that it opens without a network (phone-look, step 5). The iPhone app cannot keep
/// the web app's service worker (that needs `WKAppBoundDomains`, which would close the bridge on every server but one),
/// so the shell keeps a web archive of the page instead: written when the app leaves the screen and when the page tells
/// it today's five, shown without its scripts when the server does not answer, and removed when the person signs out
/// or changes server. It stays in the app's own caches, with complete file protection.
enum Snapshot {
    static var file: URL {
        FileManager.default.urls(for: .cachesDirectory, in: .userDomainMask)[0]
            .appendingPathComponent("last-page.webarchive")
    }

    static func store(_ data: Data, at url: URL = file) {
        try? data.write(to: url, options: [.atomic, .completeFileProtection])
    }

    static func load(from url: URL = file) -> Data? {
        guard let data = try? Data(contentsOf: url), !data.isEmpty else { return nil }
        return data
    }

    static func clear(at url: URL = file) {
        try? FileManager.default.removeItem(at: url)
    }

    /// Keeps the page shown, when it is the server's own.
    @MainActor static func save(_ web: WKWebView, server: URL) {
        guard let url = web.url, Origin.same(url, server) else { return }
        web.createWebArchiveData { result in
            if case .success(let data) = result { store(data) }
        }
    }
}
