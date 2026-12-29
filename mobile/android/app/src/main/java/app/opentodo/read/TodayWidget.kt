package app.opentodo.read

import android.app.PendingIntent
import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProvider
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.text.format.DateUtils
import android.util.TypedValue
import android.view.View
import android.widget.RemoteViews
import java.time.LocalDate
import java.time.ZoneId
import kotlin.concurrent.thread

/**
 * "Your five" on the home screen: today's five, the ones read in a quieter colour, each opening its article in the app
 * (`/?item=ID`), the title opening Read. About every hour the widget asks the server (WidgetServer); without an answer
 * it keeps what it has, with its day once that is not today, and says to open Read when it has seen nothing. What is
 * shown fits its height (WidgetFit), so no row is cut.
 */
class TodayWidget : AppWidgetProvider() {
    override fun onUpdate(c: Context, manager: AppWidgetManager, ids: IntArray) {
        draw(c, manager, ids)
        if (Prefs.widgetKey(c) == null) return
        val app = c.applicationContext
        val asking = goAsync()
        thread {
            try {
                WidgetServer.ask(app)
                refresh(app)
            } finally {
                asking.finish()
            }
        }
    }

    /** Made taller or shorter. */
    override fun onAppWidgetOptionsChanged(c: Context, manager: AppWidgetManager, id: Int, options: Bundle) =
        draw(c, manager, intArrayOf(id))

    companion object {
        private val rows = intArrayOf(R.id.row1, R.id.row2, R.id.row3, R.id.row4, R.id.row5)
        private val titles = intArrayOf(R.id.title1, R.id.title2, R.id.title3, R.id.title4, R.id.title5)
        private val sources = intArrayOf(R.id.source1, R.id.source2, R.id.source3, R.id.source4, R.id.source5)

        private const val DAY = DateUtils.FORMAT_SHOW_WEEKDAY or DateUtils.FORMAT_SHOW_DATE or DateUtils.FORMAT_NO_YEAR or DateUtils.FORMAT_ABBREV_ALL

        fun refresh(c: Context) {
            val manager = AppWidgetManager.getInstance(c)
            draw(c, manager, manager.getAppWidgetIds(ComponentName(c, TodayWidget::class.java)))
        }

        private fun draw(c: Context, manager: AppWidgetManager, ids: IntArray) {
            for (id in ids) {
                // The home screen says two heights: upright it gives the larger, on its side the smaller.
                val o = manager.getAppWidgetOptions(id)
                val upright = views(c, o.getInt(AppWidgetManager.OPTION_APPWIDGET_MAX_HEIGHT))
                val aside = views(c, o.getInt(AppWidgetManager.OPTION_APPWIDGET_MIN_HEIGHT))
                manager.updateAppWidget(id, RemoteViews(aside, upright))
            }
        }

        internal fun views(c: Context, height: Int): RemoteViews {
            val origin = Prefs.origin(c)
            val today = origin?.let { Prefs.today(c) }
            val old = Prefs.seen(c)?.takeIf { it.atZone(ZoneId.systemDefault()).toLocalDate() != LocalDate.now() }
            val v = RemoteViews(c.packageName, R.layout.widget_today)
            v.setOnClickPendingIntent(R.id.widget_head, open(c, 0, null))
            val metrics = c.resources.displayMetrics
            val fit = WidgetFit.of(today?.picks.orEmpty(), height, c.resources.configuration.fontScale)
            val picks = fit.picks
            val space = TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, WidgetFit.COMPACT_PADDING, metrics).toInt()
            v.setTextViewText(
                R.id.widget_count,
                when {
                    today == null -> ""
                    old != null -> DateUtils.formatDateTime(c, old.toEpochMilli(), DAY)
                    today.left == 0 -> c.getString(R.string.widget_done)
                    else -> c.resources.getQuantityString(R.plurals.widget_left, today.left, today.left)
                },
            )
            v.setViewVisibility(R.id.widget_empty, if (picks.isEmpty()) View.VISIBLE else View.GONE)
            v.setTextViewText(R.id.widget_empty, c.getString(if (origin == null) R.string.widget_no_server else R.string.widget_empty))
            for (i in rows.indices) {
                val p = picks.getOrNull(i)
                v.setViewVisibility(rows[i], if (p == null) View.GONE else View.VISIBLE)
                if (p == null) continue
                if (fit.compact) v.setViewPadding(rows[i], 0, space, 0, space)
                v.setViewVisibility(sources[i], if (fit.compact) View.GONE else View.VISIBLE)
                v.setTextViewText(titles[i], p.title)
                v.setTextViewText(sources[i], if (p.minutes > 0) c.getString(R.string.widget_source_minutes, p.source, p.minutes) else p.source)
                v.setTextColor(titles[i], c.getColor(if (p.read) R.color.widget_muted else R.color.widget_text))
                v.setOnClickPendingIntent(rows[i], open(c, i + 1, "$origin/?item=${p.id}"))
            }
            return v
        }

        private fun open(c: Context, code: Int, url: String?): PendingIntent {
            val i = Intent(c, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            if (url != null) i.setAction(Intent.ACTION_VIEW).setData(Uri.parse(url))
            return PendingIntent.getActivity(c, code, i, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
        }
    }
}
