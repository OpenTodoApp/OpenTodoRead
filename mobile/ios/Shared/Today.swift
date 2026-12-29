import Foundation

/// Today's five as the web app last told them (bridge version 1, `kind: "today"`; web/src/appShell.ts), or the
/// server when the widget asked (WidgetServer): what the widget shows. Mirrors mobile/android/app/src/main/java/app/opentodo/read/Today.kt.
struct Today: Codable, Equatable {
    struct Pick: Codable, Equatable, Identifiable {
        let id: Int64
        let title: String
        let source: String
        let minutes: Int
        let read: Bool
    }

    let picks: [Pick]
    /// When they came, from the page or from the server.
    var seen: Date?

    init(picks: [Pick], seen: Date? = nil) {
        self.picks = picks
        self.seen = seen
    }

    /// The day they are of, when it is not this moment's.
    func oldDay(at now: Date, calendar: Calendar = .current) -> Date? {
        seen.flatMap { calendar.isDate($0, inSameDayAs: now) ? nil : $0 }
    }

    /// The ones still to read.
    var left: Int { picks.filter { !$0.read }.count }

    static let rows = 5
    static let fileName = "today.json"

    /// A bridge message from the page (a JSON object, as WebKit hands it over); nil for anything else, so a page can
    /// never break the widget.
    static func parse(_ message: Any) -> Today? {
        guard let o = message as? [String: Any], o["v"] as? Int == 1, o["kind"] as? String == "today" else { return nil }
        return picks(o).map { Today(picks: $0, seen: Date()) }
    }

    static func picks(_ o: [String: Any]) -> [Pick]? {
        guard let raw = o["picks"] as? [[String: Any]] else { return nil }
        var picks: [Pick] = []
        for p in raw.prefix(rows) {
            guard let id = (p["id"] as? NSNumber)?.int64Value, let title = p["title"] as? String else { return nil }
            picks.append(Pick(id: id, title: String(title.prefix(300)), source: String(((p["source"] as? String) ?? "").prefix(100)),
                              minutes: (p["minutes"] as? NSNumber)?.intValue ?? 0, read: (p["read"] as? Bool) ?? false))
        }
        return picks
    }

    /// The kind of a bridge message ("today", "signed-out"), or nil.
    static func kind(_ message: Any) -> String? {
        guard let o = message as? [String: Any], o["v"] as? Int == 1, let k = o["kind"] as? String, !k.isEmpty else { return nil }
        return k
    }

    static func load() -> Today? { Store.read(fileName).flatMap { try? JSONDecoder().decode(Today.self, from: $0) } }

    static func save(_ today: Today?) {
        if let today, let data = try? JSONEncoder().encode(today) { Store.write(data, fileName) } else { Store.remove(fileName) }
    }
}

/// The app's own address for an article, which the widget's rows open: `opentodoread://item/42`.
enum AppLink {
    static let scheme = "opentodoread"

    static func item(_ id: Int64) -> URL { URL(string: "\(scheme)://item/\(id)")! }
    static let share = URL(string: "\(scheme)://share")!

    /// The page a link opens on the server: `/?item=42`, the share sheet, or nil.
    static func path(_ url: URL) -> String? {
        guard url.scheme == scheme else { return nil }
        switch url.host {
        case "item":
            guard let id = Int64(url.lastPathComponent), id > 0 else { return nil }
            return "/?item=\(id)"
        default:
            return nil
        }
    }
}

/// Words, from Localizable.strings (English and Italian).
func word(_ key: String) -> String { NSLocalizedString(key, bundle: .main, comment: "") }
