import BackgroundTasks
import Foundation
import UserNotifications

/// Notifications (OpenSpec: phone-app, "The apps notify"): what the person's watchers found and the new articles of the
/// sources they chose. Nobody stands between the phone and their server, so nothing is pushed: in the background, when
/// iOS lets it, the app asks the server for what is new with the widget's key (`GET /api/v1/widget/news`) and shows it.
/// The page turns it on and off (web/src/notify/app.ts); it is off until then.
/// Mirrors mobile/android/app/src/main/java/app/opentodo/read/News.kt.
@MainActor
final class News: NSObject {
    static let shared = News()

    /// What tells the web app that this app can notify, in the user agent.
    nonisolated static let mark = " Notify/1"
    /// The background task's name, also in project.yml.
    nonisolated static let task = "app.open-todo.read.news"
    /// After days without a network: the last of them, not a flood.
    nonisolated static let most = 20
    nonisolated private static let testTag = "test"

    // MARK: What the page asks and the server says

    /// `notify` in web/src/appShell.ts.
    struct Want: Equatable {
        let want: String
        let tag: String
    }

    nonisolated static func parse(_ message: Any) -> Want? {
        guard let o = message as? [String: Any], o["v"] as? Int == 1, o["kind"] as? String == "notify",
              let want = o["want"] as? String else { return nil }
        return Want(want: want, tag: o["tag"] as? String ?? "")
    }

    /// One notification: `open` is the address of what it is about, on the server; a new one with the same `tag` takes its place.
    struct Notice: Equatable {
        let title: String
        let body: String
        let tag: String
        let open: String
    }

    /// Whether this phone is still to be notified, up to where, and what is new.
    struct Said: Equatable {
        let on: Bool
        let upTo: Int64
        let news: [Notice]
    }

    /// Reads the server's answer; nil when there is none to speak of, such as no network or an older server.
    nonisolated static func read(status: Int, body: Data?) -> Said? {
        if status == 401 { return Said(on: false, upTo: 0, news: []) }
        guard status == 200, let body, let o = try? JSONSerialization.jsonObject(with: body) as? [String: Any],
              let on = o["on"] as? Bool, let upTo = (o["upTo"] as? NSNumber)?.int64Value,
              let list = o["news"] as? [[String: Any]] else { return nil }
        var news: [Notice] = []
        for n in list.suffix(most) {
            guard let title = n["title"] as? String, let text = n["body"] as? String, let tag = n["tag"] as? String,
                  let about = ["watcher", "item", "source"].first(where: { n[$0] != nil }), let id = n[about] else { return nil }
            news.append(Notice(title: String(title.prefix(200)), body: String(text.prefix(500)), tag: tag, open: "/?\(about)=\(id)"))
        }
        return Said(on: on, upTo: upTo, news: news)
    }

    // MARK: On and off

    private static let upToKey = "newsUpTo"

    /// The number of the last notification had from the server; nil while notifications are off.
    private var upTo: Int64? {
        get { (UserDefaults.standard.object(forKey: Self.upToKey) as? NSNumber)?.int64Value }
        set {
            if let newValue { UserDefaults.standard.set(NSNumber(value: newValue), forKey: Self.upToKey) } else { UserDefaults.standard.removeObject(forKey: Self.upToKey) }
        }
    }

    private var center: UNUserNotificationCenter { .current() }

    private func allowed() async -> Bool {
        let status = await center.notificationSettings().authorizationStatus
        return status == .authorized || status == .provisional
    }

    /// Does what the page asks; what to answer it, if anything. `makeKey` has the page make the key, when there is none.
    func answer(_ ask: Want, origin: String, makeKey: () async -> Void) async -> String? {
        switch ask.want {
        case "state":
            if upTo == nil { return "off" }
            return await allowed() ? "on" : "denied"
        case "ask":
            let granted = (try? await center.requestAuthorization(options: [.alert, .sound])) ?? false
            return granted ? "granted" : "denied"
        case "on":
            return await begin(origin: origin, makeKey: makeKey) ? "on" : "failed"
        case "test":
            if await !allowed() { return "denied" }
            guard let said = await get(after: nil), said.on else { return "failed" }
            await show(Notice(title: "OpenTodo Read", body: word("notice.test"), tag: Self.testTag, open: "/"))
            return "shown"
        case "off":
            off()
            return nil
        case "seen":
            center.removeDeliveredNotifications(withIdentifiers: [ask.tag])
            return nil
        default:
            return nil
        }
    }

    /// Begins, from now on. A key of a sign-in that ended is forgotten by the first try, and made anew for the second.
    private func begin(origin: String, makeKey: () async -> Void) async -> Bool {
        for _ in 0..<2 {
            if WidgetServer.load()?.origin != origin { await makeKey() }
            guard WidgetServer.load()?.origin == origin else { return false }
            if let said = await get(after: nil), said.on {
                upTo = said.upTo
                schedule()
                return true
            }
            if WidgetServer.load() != nil { return false }
        }
        return false
    }

    func off() {
        upTo = nil
        BGTaskScheduler.shared.cancel(taskRequestWithIdentifier: Self.task)
        center.removeAllDeliveredNotifications()
    }

    // MARK: Asking

    /// Asks iOS for a moment in the background: not before a quarter of an hour, and when is its choice.
    func schedule() {
        guard upTo != nil else { return }
        let request = BGAppRefreshTaskRequest(identifier: Self.task)
        request.earliestBeginDate = Date(timeIntervalSinceNow: 15 * 60)
        try? BGTaskScheduler.shared.submit(request)
    }

    /// iOS gave the moment: the next one is asked for first, as this one may be cut short.
    func run() async {
        schedule()
        await ask()
    }

    private var asking = false

    /// Asks for what is new and shows it.
    func ask() async {
        guard !asking, let after = upTo else { return }
        asking = true
        defer { asking = false }
        // Turned off, or begun anew, while it answered: the answer is not for now.
        guard let said = await get(after: after), upTo == after else { return }
        guard said.on else { return off() }
        upTo = said.upTo
        for n in said.news { await show(n) }
    }

    private func get(after: Int64?) async -> Said? {
        guard let kept = WidgetServer.load() else { return nil }
        let from = after.map { "?after=\($0)" } ?? ""
        let said: Said? = await withCheckedContinuation { done in
            WidgetServer.call("GET", kept.origin + WidgetServer.path + "/news" + from, key: kept.key,
                              credential: ClientIdentity.credential(for:)) { status, body in
                if status == 401, WidgetServer.load() == kept { WidgetServer.forget() }
                done.resume(returning: Self.read(status: status, body: body))
            }
        }
        // Signed out, or on another server, while it answered.
        if let now = WidgetServer.load(), now != kept { return nil }
        return said
    }

    private func show(_ n: Notice) async {
        let now = Date().timeIntervalSince1970
        // In place of a recent one it is quiet, as in the browser (web/public/sw.js); after an hour it is news again.
        let since = await center.deliveredNotifications().first { $0.request.identifier == n.tag }
            .flatMap { $0.request.content.userInfo["at"] as? Double }.flatMap { now - $0 < 3600 ? $0 : nil }
        let content = UNMutableNotificationContent()
        content.title = n.title
        content.body = n.body
        content.userInfo = ["open": n.open, "at": since ?? now]
        if since == nil { content.sound = .default } else { content.interruptionLevel = .passive }
        try? await center.add(UNNotificationRequest(identifier: n.tag, content: content, trigger: nil))
    }

    // MARK: Touched

    /// Opens an address of the server in the app; one touched before there was anyone to open it waits.
    var opens: ((String) -> Void)? {
        didSet {
            guard let opens, let waiting else { return }
            self.waiting = nil
            opens(waiting)
        }
    }
    private var waiting: String?

    /// Before the app is up, or iOS drops the touch that opened it.
    func start() { center.delegate = self }

    private func touched(_ open: String) {
        if let opens { opens(open) } else { waiting = open }
    }
}

extension News: UNUserNotificationCenterDelegate {
    /// With Read on the screen: in the list only, but for a test, which the person waits for.
    nonisolated func userNotificationCenter(_ center: UNUserNotificationCenter, willPresent notification: UNNotification,
                                            withCompletionHandler done: @escaping (UNNotificationPresentationOptions) -> Void) {
        done(notification.request.identifier == Self.testTag ? [.banner, .list, .sound] : [.list])
    }

    nonisolated func userNotificationCenter(_ center: UNUserNotificationCenter, didReceive response: UNNotificationResponse,
                                            withCompletionHandler done: @escaping () -> Void) {
        if let open = response.notification.request.content.userInfo["open"] as? String {
            Task { @MainActor in News.shared.touched(open) }
        }
        done()
    }
}
