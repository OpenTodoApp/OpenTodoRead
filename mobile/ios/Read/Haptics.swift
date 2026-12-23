import UIKit

/// The small feedback the page asks for (`haptic` in web/src/appShell.ts), as OpenTodo's shell gives it: WebKit has
/// no `navigator.vibrate`, so the page names a feel and the app plays the phone's own. A feel this app does not know
/// plays the tick, so a newer page never fails.
enum Haptics {
    enum Feel: String {
        /// A light tap: a card put off, skipped or held, a pull far enough to refresh.
        case tick
        /// An article kept.
        case success
        /// A place chosen in the tab bar.
        case selection
    }

    /// The feel of a `haptic` message of version 1; nil for any other message.
    static func parse(_ message: Any) -> Feel? {
        guard let o = message as? [String: Any], o["v"] as? Int == 1, o["kind"] as? String == "haptic" else { return nil }
        return Feel(rawValue: o["feel"] as? String ?? "") ?? .tick
    }

    @MainActor static func play(_ feel: Feel) {
        switch feel {
        case .tick: UIImpactFeedbackGenerator(style: .light).impactOccurred()
        case .success: UINotificationFeedbackGenerator().notificationOccurred(.success)
        case .selection: UISelectionFeedbackGenerator().selectionChanged()
        }
    }
}
