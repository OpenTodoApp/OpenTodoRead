import SwiftUI
import WidgetKit

/// The app: the person's own Read server in a web view, as OpenTodo's iOS shell does with OpenTodo. The web app is the
/// whole engine; the app adds what only an app can: the share extension, the widget "Your five", the Back swipe, and
/// staying on the one server it was given (other addresses open in Safari).
@main
struct ReadApp: App {
    @StateObject private var model = AppModel()

    init() { News.shared.start() }

    var body: some Scene {
        WindowGroup {
            RootView()
                .environmentObject(model)
                .onOpenURL { model.open($0) }
        }
        .backgroundTask(.appRefresh(News.task)) { await News.shared.run() }
    }
}

/// Which screen shows, and the address the web view should open next (a widget's article, a shared page).
@MainActor
final class AppModel: ObservableObject {
    /// What tells the web app that it can ask for another server (`server` in web/src/appShell.ts), in the user agent.
    nonisolated static let serverMark = " Server/1"

    @Published var origin: String? = Prefs.origin
    /// An address for the web view to load, set by a link or a share; the shell clears it once loaded.
    @Published var pending: URL?

    init() {
        ClientIdentity.forget(unlessFor: origin)
        WidgetServer.forget(unlessFor: origin)
        News.shared.opens = { [weak self] path in
            guard let self, let origin = self.origin else { return }
            self.pending = URL(string: origin + path)
        }
    }

    func connected(_ origin: String) {
        ClientIdentity.forget(unlessFor: origin)
        Prefs.origin = origin
        WidgetCenter.shared.reloadAllTimelines()
        self.origin = origin
    }

    func changeServer() {
        Prefs.origin = nil
        News.shared.off()
        ClientIdentity.forget()
        WidgetServer.end()
        Snapshot.clear()
        WidgetCenter.shared.reloadAllTimelines()
        origin = nil
    }

    /// `opentodoread://item/42` from the widget, `opentodoread://share` from the share extension.
    func open(_ url: URL) {
        guard let origin else { return }
        if url.host == "share" {
            pending = Shared.take()?.address(origin: origin)
        } else if let path = AppLink.path(url) {
            pending = URL(string: origin + path)
        }
    }

    /// A share left while the app was not running.
    func takeShared() {
        guard let origin, let address = Shared.take()?.address(origin: origin) else { return }
        pending = address
    }
}

struct RootView: View {
    @EnvironmentObject var model: AppModel
    @Environment(\.scenePhase) private var phase

    var body: some View {
        Group {
            if let origin = model.origin {
                ShellView(origin: origin).id(origin)
            } else {
                SetupView()
            }
        }
        .background(StatusBarInstaller())
        .onChange(of: phase) { _, now in
            if now == .active {
                model.takeShared()
                Task { await News.shared.ask() }
            } else if now == .background {
                News.shared.schedule()
            }
        }
    }
}
