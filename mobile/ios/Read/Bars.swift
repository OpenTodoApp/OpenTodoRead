import SwiftUI
import UIKit

/// The room of the status bar and the home indicator, in the colour of the page's canvas, with icons that can be read
/// on it, as OpenTodo's shell does. The page tells the colour whenever the theme changes (`bars` in
/// web/src/appShell.ts); the app keeps it, so the next launch starts in it. Only the status bar style is set: a colour
/// scheme override would also change `prefers-color-scheme` inside the web view, and a theme that follows the phone
/// would flip.
@MainActor
final class Bars: ObservableObject {
    static let shared = Bars()
    private static let key = "bars"

    /// The canvas's colour as `#rrggbb`, or nil before the page first told it (the launch colour shows).
    @Published private(set) var hex: String? = UserDefaults.standard.string(forKey: key).flatMap { Bars.rgb($0) == nil ? nil : $0 }

    var color: Color? { hex.flatMap(Bars.rgb).map { Color(red: $0.r, green: $0.g, blue: $0.b) } }

    /// The page's message; anything that is not a `#rrggbb` colour changes nothing.
    func show(_ message: Any) {
        guard let hex = Bars.parse(message), hex != self.hex else { return }
        self.hex = hex
        UserDefaults.standard.set(hex, forKey: Bars.key)
        StatusBar.update()
    }

    /// The status bar's icons: dark on a light canvas, light on a dark one; the phone's own before the page told.
    var style: UIStatusBarStyle {
        guard let rgb = hex.flatMap(Bars.rgb) else { return .default }
        return Bars.lightBackground(rgb) ? .darkContent : .lightContent
    }

    // MARK: Pure parts, pinned by ReadTests

    /// The colour of a `bars` message of version 1, lower-cased.
    nonisolated static func parse(_ message: Any) -> String? {
        guard let o = message as? [String: Any], o["v"] as? Int == 1, o["kind"] as? String == "bars",
              let hex = o["color"] as? String, rgb(hex) != nil else { return nil }
        return hex.lowercased()
    }

    nonisolated static func rgb(_ hex: String) -> (r: Double, g: Double, b: Double)? {
        guard hex.count == 7, hex.first == "#", let n = UInt32(hex.dropFirst(), radix: 16) else { return nil }
        return (Double(n >> 16 & 0xFF) / 255, Double(n >> 8 & 0xFF) / 255, Double(n & 0xFF) / 255)
    }

    /// Dark icons go on a colour whose relative luminance (WCAG) is above the middle grey's.
    nonisolated static func lightBackground(_ c: (r: Double, g: Double, b: Double)) -> Bool {
        func channel(_ v: Double) -> Double { v <= 0.03928 ? v / 12.92 : pow((v + 0.055) / 1.055, 2.4) }
        return 0.2126 * channel(c.r) + 0.7152 * channel(c.g) + 0.0722 * channel(c.b) > 0.179
    }
}

/// Asks the window's root for the status bar style of `Bars`.
@MainActor
enum StatusBar {
    private static weak var controller: StatusBarController?

    static func update() { controller?.setNeedsStatusBarAppearanceUpdate() }

    /// Puts the window's root controller inside one that answers the status bar style. SwiftUI's own root keeps
    /// everything it does (scenes, `onOpenURL`, sheets); it only stops being asked for the style.
    static func install(in window: UIWindow?) {
        guard let window, let root = window.rootViewController, !(root is StatusBarController) else { return }
        let wrapper = StatusBarController(content: root)
        window.rootViewController = wrapper
        controller = wrapper
        wrapper.setNeedsStatusBarAppearanceUpdate()
    }
}

/// The window's root: SwiftUI's hosting controller as its only child, and the status bar style.
final class StatusBarController: UIViewController {
    private let content: UIViewController

    init(content: UIViewController) {
        self.content = content
        super.init(nibName: nil, bundle: nil)
    }

    @available(*, unavailable)
    required init?(coder: NSCoder) { fatalError("init(coder:) is not used") }

    override func viewDidLoad() {
        super.viewDidLoad()
        addChild(content)
        content.view.frame = view.bounds
        content.view.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        view.addSubview(content.view)
        content.didMove(toParent: self)
    }

    override var preferredStatusBarStyle: UIStatusBarStyle { Bars.shared.style }
    override var childForStatusBarStyle: UIViewController? { nil }
    override var childForStatusBarHidden: UIViewController? { content }
    override var childForHomeIndicatorAutoHidden: UIViewController? { content }
    override var childForScreenEdgesDeferringSystemGestures: UIViewController? { content }
}

/// An empty view behind the app that finds the window SwiftUI made and has `StatusBar` take its root: SwiftUI's app
/// lifecycle offers no other way to the root controller without replacing the window it manages.
struct StatusBarInstaller: UIViewRepresentable {
    func makeUIView(context: Context) -> UIView { Probe() }
    func updateUIView(_ uiView: UIView, context: Context) {}

    private final class Probe: UIView {
        override init(frame: CGRect) {
            super.init(frame: frame)
            isUserInteractionEnabled = false
            isAccessibilityElement = false
        }

        @available(*, unavailable)
        required init?(coder: NSCoder) { fatalError("init(coder:) is not used") }

        override func didMoveToWindow() {
            super.didMoveToWindow()
            guard window != nil else { return }
            // After this pass: the root is not replaced while the view tree is being built.
            Task { @MainActor [weak self] in StatusBar.install(in: self?.window) }
        }
    }
}
