import Foundation

/// A page shared from another app, left in the App Group by the share extension for the app to open as the web app's
/// share sheet (`/share?title=…&text=…&url=…`, the same address the web share target uses).
struct Shared: Codable, Equatable {
    let title: String?
    let text: String?
    let url: String?

    static let fileName = "share.json"

    /// The share sheet's address on a server. Every value is encoded but the unreserved characters, so a shared URL's
    /// own `&` and `=` stay inside its value.
    func address(origin: String) -> URL? {
        let unreserved = CharacterSet(charactersIn: "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~")
        var q: [String] = []
        func add(_ name: String, _ value: String?, _ limit: Int) {
            guard let value, !value.isEmpty, let v = String(value.prefix(limit)).addingPercentEncoding(withAllowedCharacters: unreserved) else { return }
            q.append("\(name)=\(v)")
        }
        add("title", title, 500)
        add("text", text, 2000)
        add("url", url, 2000)
        return q.isEmpty ? nil : URL(string: origin + "/share?" + q.joined(separator: "&"))
    }

    /// The one waiting, taken out of the App Group.
    static func take() -> Shared? {
        defer { Store.remove(fileName) }
        return Store.read(fileName).flatMap { try? JSONDecoder().decode(Shared.self, from: $0) }
    }

    func leave() {
        if let data = try? JSONEncoder().encode(self) { Store.write(data, Shared.fileName) }
    }
}
