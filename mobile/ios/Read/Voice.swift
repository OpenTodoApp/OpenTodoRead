import AVFoundation

/// The phone's own voice, for an article read aloud (`voice` in web/src/appShell.ts, web/src/player/appVoice.ts). WebKit
/// speaks in a sound session of its own, which the silent switch silences; the app speaks in the one of what is listened
/// to, as an episode does. The page says each sentence and hears back where it is, as from a browser's voice.
@MainActor
final class Voice: NSObject, AVSpeechSynthesizerDelegate {
    /// What tells the web app that this app can speak, in the user agent.
    nonisolated static let mark = " Voice/1"
    /// The page says a sentence at a time, and cuts the long ones far below this.
    nonisolated static let longest = 4000

    enum Want: Equatable {
        case voices
        case say(id: Int, text: String, voice: String, rate: Double)
        case stop
    }

    /// Answers the page: the event's detail.
    var tell: (([String: Any]) -> Void)?
    private let synth = AVSpeechSynthesizer()
    /// The sentence being said: what a stopped one still tells is not about it.
    private var saying: (id: Int, utterance: AVSpeechUtterance)?

    override init() {
        super.init()
        synth.delegate = self
        NotificationCenter.default.addObserver(self, selector: #selector(voicesChanged),
                                               name: AVSpeechSynthesizer.availableVoicesDidChangeNotification, object: nil)
    }

    func answer(_ want: Want) {
        switch want {
        case .voices: tellVoices()
        case let .say(id, text, voice, rate): say(id, text, voice, rate)
        case .stop: stop()
        }
    }

    private func tellVoices() {
        let own = AVSpeechSynthesisVoice.currentLanguageCode()
        tell?(["voices": AVSpeechSynthesisVoice.speechVoices().map { v in
            ["uri": v.identifier, "name": v.name, "lang": v.language, "default": v.language == own && v.quality == .default] as [String: Any]
        }])
    }

    private func say(_ id: Int, _ text: String, _ voice: String, _ rate: Double) {
        saying = nil
        synth.stopSpeaking(at: .immediate)
        let session = AVAudioSession.sharedInstance()
        try? session.setCategory(.playback, mode: .spokenAudio)
        try? session.setActive(true)
        let u = AVSpeechUtterance(string: text)
        u.voice = AVSpeechSynthesisVoice(identifier: voice)
        u.rate = Voice.rate(rate)
        saying = (id, u)
        synth.speak(u)
    }

    /// The other apps' sound, if it was stopped for the voice, may go on.
    func stop() {
        guard saying != nil || synth.isSpeaking else { return }
        saying = nil
        synth.stopSpeaking(at: .immediate)
        try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation)
    }

    @objc nonisolated private func voicesChanged() {
        Task { @MainActor [weak self] in self?.tellVoices() }
    }

    private func said(_ what: String, _ utterance: ObjectIdentifier, at: Int = 0) {
        guard let saying, ObjectIdentifier(saying.utterance) == utterance else { return }
        // The next sentence comes at once: the session stays until the page says stop.
        if what == "end" || what == "cancel" { self.saying = nil }
        tell?(["id": saying.id, "said": what, "at": at])
    }

    nonisolated func speechSynthesizer(_ synthesizer: AVSpeechSynthesizer, didStart utterance: AVSpeechUtterance) {
        let of = ObjectIdentifier(utterance)
        Task { @MainActor [weak self] in self?.said("start", of) }
    }

    nonisolated func speechSynthesizer(_ synthesizer: AVSpeechSynthesizer, willSpeakRangeOfSpeechString range: NSRange, utterance: AVSpeechUtterance) {
        let of = ObjectIdentifier(utterance), at = range.location
        Task { @MainActor [weak self] in self?.said("word", of, at: at) }
    }

    nonisolated func speechSynthesizer(_ synthesizer: AVSpeechSynthesizer, didFinish utterance: AVSpeechUtterance) {
        let of = ObjectIdentifier(utterance)
        Task { @MainActor [weak self] in self?.said("end", of) }
    }

    /// A call, or another app, took the sound.
    nonisolated func speechSynthesizer(_ synthesizer: AVSpeechSynthesizer, didPause utterance: AVSpeechUtterance) {
        let of = ObjectIdentifier(utterance)
        Task { @MainActor [weak self] in self?.said("cancel", of) }
    }

    nonisolated func speechSynthesizer(_ synthesizer: AVSpeechSynthesizer, didCancel utterance: AVSpeechUtterance) {
        let of = ObjectIdentifier(utterance)
        Task { @MainActor [weak self] in self?.said("cancel", of) }
    }

    // MARK: Pure parts, pinned by ReadTests

    /// A `voice` message of version 1; nil for any other.
    nonisolated static func parse(_ message: Any) -> Want? {
        guard let o = message as? [String: Any], o["v"] as? Int == 1, o["kind"] as? String == "voice" else { return nil }
        switch o["want"] as? String {
        case "voices": return .voices
        case "stop": return .stop
        case "say":
            guard let id = o["id"] as? Int, let text = o["text"] as? String, !text.isEmpty, let voice = o["voice"] as? String else { return nil }
            return .say(id: id, text: String(text.prefix(longest)), voice: voice, rate: (o["rate"] as? NSNumber)?.doubleValue ?? 1)
        default: return nil
        }
    }

    /// The speed of the page (1 is the voice's own) as the phone counts it, the way WebKit does.
    nonisolated static func rate(_ page: Double) -> Float {
        let own = AVSpeechUtteranceDefaultSpeechRate
        let r = Float(page)
        return r < 1 ? max(AVSpeechUtteranceMinimumSpeechRate, r * own)
            : min(AVSpeechUtteranceMaximumSpeechRate, own + (r - 1) * (AVSpeechUtteranceMaximumSpeechRate - own))
    }
}
