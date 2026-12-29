import SwiftUI
import WidgetKit

/// "Your five" on the home screen, as the Android widget: today's five, the ones read in a quieter colour, each
/// opening its article in the app. About every hour the widget asks the server (WidgetServer); without an answer it
/// keeps what it has, with its day once that is not today, and says to open Read when it has seen nothing.
struct TodayEntry: TimelineEntry {
    let date: Date
    let today: Today?
}

struct TodayProvider: TimelineProvider {
    func placeholder(in context: Context) -> TodayEntry { TodayEntry(date: .now, today: .sample) }

    func getSnapshot(in context: Context, completion: @escaping (TodayEntry) -> Void) {
        completion(TodayEntry(date: .now, today: context.isPreview ? (Today.load() ?? .sample) : Today.load()))
    }

    /// The app asks for a new timeline whenever the page tells it the five, and the widget when it is time to ask. At
    /// midnight they become another day's.
    func getTimeline(in context: Context, completion: @escaping (Timeline<TodayEntry>) -> Void) {
        WidgetServer.refresh { next in
            let now = Date(), today = Today.load()
            var entries = [TodayEntry(date: now, today: today)]
            if let midnight = Calendar.current.nextDate(after: now, matching: DateComponents(hour: 0), matchingPolicy: .nextTime) {
                entries.append(TodayEntry(date: midnight, today: today))
            }
            completion(Timeline(entries: entries, policy: next.map { .after($0) } ?? .never))
        }
    }
}

extension Today {
    static let sample = Today(picks: [
        Pick(id: 1, title: "The night trains are back, and they are full", source: "Il Post", minutes: 6, read: false),
        Pick(id: 2, title: "What a year of four-day weeks taught one city", source: "The Guardian", minutes: 9, read: false),
        Pick(id: 3, title: "A short history of the semicolon", source: "Aeon", minutes: 12, read: true),
    ])
}

struct TodayWidgetView: View {
    let entry: TodayEntry
    @Environment(\.widgetFamily) private var family

    private var rows: Int {
        switch family {
        case .systemSmall: 1
        case .systemMedium: 3
        default: Today.rows
        }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: family == .systemSmall ? 6 : 8) {
            HStack(alignment: .firstTextBaseline) {
                Text(word("widget.title")).font(.system(.headline, design: .serif))
                Spacer(minLength: 4)
                if let today = entry.today {
                    Text(today.oldDay(at: entry.date).map { $0.formatted(.dateTime.weekday(.abbreviated).day().month(.abbreviated)) }
                        ?? (today.left == 0 ? word("widget.done") : String(format: word("widget.left"), today.left)))
                        .font(.caption).foregroundStyle(Color.accentColor)
                }
            }
            if let picks = entry.today?.picks, !picks.isEmpty {
                ForEach(picks.prefix(rows)) { p in
                    Link(destination: AppLink.item(p.id)) {
                        VStack(alignment: .leading, spacing: 1) {
                            Text(p.title)
                                .font(family == .systemSmall ? .footnote : .subheadline)
                                .lineLimit(2)
                                .foregroundStyle(p.read ? .secondary : .primary)
                            Text(p.minutes > 0 ? String(format: word("widget.minutes"), p.source, p.minutes) : p.source)
                                .font(.caption2).foregroundStyle(.secondary).lineLimit(1)
                        }
                    }
                }
                Spacer(minLength: 0)
            } else {
                Text(word("widget.empty")).font(.footnote).foregroundStyle(.secondary)
                Spacer(minLength: 0)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        .containerBackground(.background, for: .widget)
    }
}

struct TodayWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "today", provider: TodayProvider()) { TodayWidgetView(entry: $0) }
            .configurationDisplayName(word("widget.title"))
            .description(word("widget.description"))
            .supportedFamilies([.systemSmall, .systemMedium, .systemLarge])
    }
}

@main
struct ReadWidgets: WidgetBundle {
    var body: some Widget { TodayWidget() }
}
