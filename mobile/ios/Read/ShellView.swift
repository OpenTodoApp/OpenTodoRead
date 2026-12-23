import SwiftUI
import UIKit
import WebKit
import WidgetKit

/// The server's web app in a WKWebView. Only its own origin opens inside; other links go to Safari. The page tells the
/// app today's five (the bridge, `readApp`), accepted only from the saved origin's main frame. The edge swipe goes
/// back in the web history, which closes an open article. When the server does not answer, a native page says so.
struct ShellView: View {
    let origin: String
    @EnvironmentObject var model: AppModel
    @State private var failed = false
    @State private var reload = 0

    var body: some View {
        ZStack {
            Color("LaunchBackground").ignoresSafeArea()
            WebShell(origin: origin, pending: $model.pending, failed: $failed, reload: reload)
                .ignoresSafeArea(.container, edges: .bottom)
            if failed {
                VStack(spacing: 12) {
                    Text(word("shell.unreachable")).font(.title2)
                    Text(origin).font(.subheadline).foregroundStyle(.secondary)
                    Button(word("shell.tryAgain")) { failed = false; reload += 1 }
                        .buttonStyle(.borderedProminent)
                        .frame(minHeight: 44)
                    Button(word("shell.changeServer")) { model.changeServer() }
                        .frame(minHeight: 44)
                }
                .padding(24)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .background(Color("LaunchBackground").ignoresSafeArea())
            }
        }
    }
}

struct WebShell: UIViewRepresentable {
    let origin: String
    @Binding var pending: URL?
    @Binding var failed: Bool
    let reload: Int

    func makeCoordinator() -> Coordinator { Coordinator(origin: origin, failed: $failed) }

    func makeUIView(context: Context) -> WKWebView {
        let config = WKWebViewConfiguration()
        config.websiteDataStore = .default()
        config.allowsInlineMediaPlayback = true
        config.applicationNameForUserAgent = "OpenTodoRead-iOS/" + (Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? "dev")
        // The bridge; the coordinator is held weakly so the web view does not keep it alive.
        config.userContentController.add(WeakHandler(context.coordinator), name: Coordinator.bridge)
        let web = WKWebView(frame: .zero, configuration: config)
        web.navigationDelegate = context.coordinator
        web.uiDelegate = context.coordinator
        web.allowsBackForwardNavigationGestures = true
        web.isOpaque = false
        web.backgroundColor = .clear
        web.scrollView.contentInsetAdjustmentBehavior = .never
        #if DEBUG
        if #available(iOS 16.4, *) { web.isInspectable = true }
        #endif
        context.coordinator.web = web
        context.coordinator.lastReload = reload
        web.load(URLRequest(url: pending ?? URL(string: origin + "/")!))
        DispatchQueue.main.async { pending = nil }
        return web
    }

    func updateUIView(_ web: WKWebView, context: Context) {
        if let url = pending {
            web.load(URLRequest(url: url))
            DispatchQueue.main.async { pending = nil }
        }
        if reload != context.coordinator.lastReload {
            context.coordinator.lastReload = reload
            if web.url == nil { web.load(URLRequest(url: URL(string: origin + "/")!)) } else { web.reload() }
        }
    }

    final class Coordinator: NSObject, WKNavigationDelegate, WKUIDelegate, WKScriptMessageHandler {
        static let bridge = "readApp"
        let origin: String
        let originURL: URL
        @Binding var failed: Bool
        weak var web: WKWebView?
        var lastReload = 0

        init(origin: String, failed: Binding<Bool>) {
            self.origin = origin
            originURL = URL(string: origin)!
            _failed = failed
        }

        // MARK: The bridge (web/src/appShell.ts)

        func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage) {
            let frame = message.frameInfo
            let o = frame.securityOrigin
            guard frame.isMainFrame,
                  Origin.signature(scheme: o.protocol, host: o.host, port: o.port) == Origin.signature(originURL) else { return }
            switch Today.kind(message.body) {
            case "today":
                guard let today = Today.parse(message.body) else { return }
                Today.save(today)
                WidgetCenter.shared.reloadAllTimelines()
            case "signed-out":
                Today.save(nil)
                WidgetCenter.shared.reloadAllTimelines()
            default:
                break
            }
        }

        // MARK: Navigation

        func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction,
                     decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
            guard let url = action.request.url else { return decisionHandler(.cancel) }
            // An article's embedded frames (a video, a post) load as they are; only the page itself is held to the server.
            if action.targetFrame?.isMainFrame == false { return decisionHandler(.allow) }
            if Origin.same(url, originURL) || url.scheme == "about" { return decisionHandler(.allow) }
            if ["https", "http", "mailto"].contains(url.scheme?.lowercased() ?? "") { UIApplication.shared.open(url) }
            decisionHandler(.cancel)
        }

        /// `target="_blank"`: never a second web view; the server's pages open here, the rest in Safari.
        func webView(_ webView: WKWebView, createWebViewWith configuration: WKWebViewConfiguration,
                     for action: WKNavigationAction, windowFeatures: WKWindowFeatures) -> WKWebView? {
            if let url = action.request.url {
                if Origin.same(url, originURL) { webView.load(action.request) } else { UIApplication.shared.open(url) }
            }
            return nil
        }

        func webView(_ webView: WKWebView, didFinish navigation: WKNavigation!) {
            if let url = webView.url, Origin.same(url, originURL) { failed = false }
        }

        func webView(_ webView: WKWebView, didFailProvisionalNavigation navigation: WKNavigation!, withError error: Error) {
            // A link that was cancelled (to Safari) is no failure.
            if (error as NSError).code == NSURLErrorCancelled || (error as NSError).code == 102 { return }
            failed = true
        }

        func webViewWebContentProcessDidTerminate(_ webView: WKWebView) { webView.reload() }
    }

    /// WKUserContentController keeps its handlers strongly; this breaks the cycle with the coordinator.
    final class WeakHandler: NSObject, WKScriptMessageHandler {
        weak var target: WKScriptMessageHandler?
        init(_ target: WKScriptMessageHandler) { self.target = target }
        func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage) {
            target?.userContentController(controller, didReceive: message)
        }
    }
}
