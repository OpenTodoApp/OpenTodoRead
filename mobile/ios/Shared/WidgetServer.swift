import Foundation
import Security

/// The app's own way to the server: a key that opens today's five and what to notify (Read/News.swift), and nothing
/// else (internal/server/widget.go there), made when the page is signed in and ended with it. A server without it, such as an older one, leaves the
/// widget with what the page told the app. Mirrors mobile/android/app/src/main/java/app/opentodo/read/WidgetServer.kt.
enum WidgetServer {
    struct Key: Codable, Equatable {
        let origin: String
        let key: String
        /// The server asks for a certificate, which the widget cannot offer: only the app asks with this key.
        var appOnly: Bool?
    }

    static let prefix = "otw_"
    static let path = "/api/v1/widget"

    // MARK: When

    /// The news of the morning choose the five, so nothing is asked in the night.
    private static let morning = 5
    private static let rest: TimeInterval = 10 * 60

    /// Whether to ask at this moment, for five that came at `seen`: from the server, or from the page a moment ago.
    static func due(_ now: Date, seen: Date?, calendar: Calendar = .current) -> Bool {
        calendar.component(.hour, from: now) >= morning && seen.map { abs(now.timeIntervalSince($0)) >= rest } != false
    }

    /// When to ask again: in an hour, or in the morning. iOS has the last word.
    static func next(after now: Date, calendar: Calendar = .current) -> Date {
        if calendar.component(.hour, from: now) < morning,
           let at = calendar.date(bySettingHour: morning, minute: 0, second: 0, of: now), at > now { return at }
        return now.addingTimeInterval(3600)
    }

    // MARK: What the server says

    enum Answer: Equatable {
        case five(Today)
        /// The key opens nothing any more.
        case ended
        case nothing
    }

    static func read(status: Int, body: Data?, now: Date = Date()) -> Answer {
        if status == 401 { return .ended }
        guard status == 200, let body, let o = try? JSONSerialization.jsonObject(with: body) as? [String: Any],
              let picks = Today.picks(o) else { return .nothing }
        return .five(Today(picks: picks, seen: now))
    }

    /// Asks for the five when it is time and keeps them, then says when to ask again; nil without a key.
    static func refresh(done: @escaping (Date?) -> Void) {
        guard let kept = load(), kept.appOnly != true else { return done(nil) }
        guard due(Date(), seen: Today.load()?.seen) else { return done(next(after: Date())) }
        let language = Bundle.main.preferredLocalizations.first ?? "en"
        call("GET", kept.origin + path + "/today?lang=" + language, key: kept.key) { status, body in
            // Signed out, or on another server, while it answered.
            guard load() == kept else { return done(nil) }
            switch read(status: status, body: body) {
            case .five(let today): Today.save(today)
            case .ended: forget()
            case .nothing: break
            }
            done(load() == nil ? nil : next(after: Date()))
        }
    }

    /// What a page of the server runs to have the key made, with its own sign-in.
    static let make = """
        const r = await fetch('\(path)/key', { method: 'POST' })
        return r.ok ? (await r.json()).key : null
        """

    /// Leaving a server: its key ends there too, when it can be told.
    static func end() {
        guard let kept = load() else { return }
        forget()
        call("DELETE", kept.origin + path + "/key", key: kept.key) { _, _ in }
    }

    static func call(_ method: String, _ address: String, key: String, credential: @escaping (URLProtectionSpace) -> URLCredential? = { _ in nil },
                     done: @escaping (Int, Data?) -> Void) {
        guard let url = URL(string: address) else { return done(0, nil) }
        var request = URLRequest(url: url, cachePolicy: .reloadIgnoringLocalCacheData, timeoutInterval: 20)
        request.httpMethod = method
        request.setValue("Bearer " + key, forHTTPHeaderField: "Authorization")
        let session = URLSession(configuration: .ephemeral, delegate: Stay(credential: credential), delegateQueue: nil)
        session.dataTask(with: request) { data, response, _ in done((response as? HTTPURLResponse)?.statusCode ?? 0, data) }.resume()
        session.finishTasksAndInvalidate()
    }

    /// The key is for this server: a redirect is not followed.
    private final class Stay: NSObject, URLSessionTaskDelegate {
        let credential: (URLProtectionSpace) -> URLCredential?
        init(credential: @escaping (URLProtectionSpace) -> URLCredential?) { self.credential = credential }

        func urlSession(_ session: URLSession, task: URLSessionTask, didReceive challenge: URLAuthenticationChallenge,
                        completionHandler: @escaping (URLSession.AuthChallengeDisposition, URLCredential?) -> Void) {
            if let mine = credential(challenge.protectionSpace) { completionHandler(.useCredential, mine) } else { completionHandler(.performDefaultHandling, nil) }
        }

        func urlSession(_ session: URLSession, task: URLSessionTask, willPerformHTTPRedirection response: HTTPURLResponse,
                        newRequest request: URLRequest, completionHandler: @escaping (URLRequest?) -> Void) {
            completionHandler(nil)
        }
    }

    // MARK: The key, in the keychain the app and its widget share

    /// The App Group is a keychain group too, so the key needs no other entitlement.
    private static var item: [CFString: Any] {
        [kSecClass: kSecClassGenericPassword, kSecAttrService: "widget", kSecAttrAccount: "today", kSecAttrAccessGroup: Store.group]
    }

    static func load() -> Key? {
        var out: CFTypeRef?
        let query = item.merging([kSecReturnData: true, kSecMatchLimit: kSecMatchLimitOne]) { $1 }
        guard SecItemCopyMatching(query as CFDictionary, &out) == errSecSuccess, let data = out as? Data else { return nil }
        return try? JSONDecoder().decode(Key.self, from: data)
    }

    /// Readable by the widget once the phone was unlocked after it started; never in a backup or on another device.
    static func save(_ key: Key) {
        guard let data = try? JSONEncoder().encode(key) else { return }
        forget()
        let new = item.merging([kSecValueData: data, kSecAttrAccessible: kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly]) { $1 }
        SecItemAdd(new as CFDictionary, nil)
    }

    static func forget() { SecItemDelete(item as CFDictionary) }

    /// Forgets a key of another server, or of an install before this one: the keychain outlives the app.
    static func forget(unlessFor origin: String?) {
        if let kept = load(), kept.origin != origin { forget() }
    }
}
