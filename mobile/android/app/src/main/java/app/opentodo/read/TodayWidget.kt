package app.opentodo.read

import android.app.PendingIntent
import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProvider
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.view.View
import android.widget.RemoteViews

/**
 * "Your five" on the home screen: today's five as the page last told them, the ones read in a quieter colour, each
 * opening its article in the app (`/?item=ID`), the title opening Read. Nothing is fetched by the widget itself: it
 * has no session, so it shows what the app saw, and says to open Read when it has seen nothing.
 */
class TodayWidget : AppWidgetProvider() {
    override fun onUpdate(c: Context, manager: AppWidgetManager, ids: IntArray) = draw(c, manager, ids)

    companion object {
        private val rows = intArrayOf(R.id.row1, R.id.row2, R.id.row3, R.id.row4, R.id.row5)
        private val titles = intArrayOf(R.id.title1, R.id.title2, R.id.title3, R.id.title4, R.id.title5)
        private val sources = intArrayOf(R.id.source1, R.id.source2, R.id.source3, R.id.source4, R.id.source5)

        fun refresh(c: Context) {
            val manager = AppWidgetManager.getInstance(c)
            draw(c, manager, manager.getAppWidgetIds(ComponentName(c, TodayWidget::class.java)))
        }

        private fun draw(c: Context, manager: AppWidgetManager, ids: IntArray) {
            if (ids.isEmpty()) return
            val origin = Prefs.origin(c)
            val today = origin?.let { Prefs.today(c) }
            val v = RemoteViews(c.packageName, R.layout.widget_today)
            v.setOnClickPendingIntent(R.id.widget_head, open(c, 0, null))
            val picks = today?.picks.orEmpty()
            v.setTextViewText(
                R.id.widget_count,
                when {
                    today == null -> ""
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
                v.setTextViewText(titles[i], p.title)
                v.setTextViewText(sources[i], if (p.minutes > 0) c.getString(R.string.widget_source_minutes, p.source, p.minutes) else p.source)
                v.setTextColor(titles[i], c.getColor(if (p.read) R.color.widget_muted else R.color.widget_text))
                v.setOnClickPendingIntent(rows[i], open(c, i + 1, "$origin/?item=${p.id}"))
            }
            manager.updateAppWidget(ids, v)
        }

        private fun open(c: Context, code: Int, url: String?): PendingIntent {
            val i = Intent(c, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            if (url != null) i.setAction(Intent.ACTION_VIEW).setData(Uri.parse(url))
            return PendingIntent.getActivity(c, code, i, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
        }
    }
}
