import Foundation

/// What the app keeps of its own: the server's origin. Changing it forgets the widget's five (another server's are not
/// this one's).
enum Prefs {
    private static let originKey = "origin"

    static var origin: String? {
        get { UserDefaults.standard.string(forKey: originKey) }
        set {
            if let newValue { UserDefaults.standard.set(newValue, forKey: originKey) } else { UserDefaults.standard.removeObject(forKey: originKey) }
            Today.save(nil)
        }
    }
}
