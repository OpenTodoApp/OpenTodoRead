package app.opentodo.read

import android.content.Context
import java.time.Instant

/** What the app keeps: the server's origin, the last five the page told it for the widget, its canvas's colour,
 * the key it asks the server with, how far it has notified, and the name of the certificate chosen for the server. */
object Prefs {
    private const val FILE = "read"
    private const val ORIGIN = "origin"
    private const val TODAY = "today"
    private const val SEEN = "seen"
    private const val WIDGET_KEY = "widgetKey"
    private const val NEWS = "news"
    private const val BARS = "bars"
    private const val CERTIFICATE = "certificate"
    private const val CERTIFICATE_FOR = "certificateFor"

    private fun prefs(c: Context) = c.getSharedPreferences(FILE, Context.MODE_PRIVATE)

    fun origin(c: Context): String? = prefs(c).getString(ORIGIN, null)

    fun setOrigin(c: Context, origin: String?) {
        prefs(c).edit().apply {
            if (origin == null) remove(ORIGIN) else putString(ORIGIN, origin)
            // Another server's five are not this one's.
            remove(TODAY).remove(SEEN).remove(WIDGET_KEY).remove(NEWS)
        }.apply()
    }

    fun today(c: Context): Today? = prefs(c).getString(TODAY, null)?.let { Today.parse(it) }

    fun setToday(c: Context, message: String?) {
        prefs(c).edit().apply {
            if (message == null) remove(TODAY).remove(SEEN) else putString(TODAY, message).putLong(SEEN, System.currentTimeMillis())
        }.apply()
    }

    /** When the five came, from the page or from the server. */
    fun seen(c: Context): Instant? = prefs(c).takeIf { it.contains(SEEN) }?.let { Instant.ofEpochMilli(it.getLong(SEEN, 0)) }

    fun widgetKey(c: Context): String? = prefs(c).getString(WIDGET_KEY, null)

    fun setWidgetKey(c: Context, key: String?) {
        prefs(c).edit().apply { if (key == null) remove(WIDGET_KEY) else putString(WIDGET_KEY, key) }.apply()
    }

    /** The number of the last notification had from the server; null while notifications are off. */
    fun news(c: Context): Long? = prefs(c).takeIf { it.contains(NEWS) }?.getLong(NEWS, 0)

    fun setNews(c: Context, upTo: Long?) {
        prefs(c).edit().apply { if (upTo == null) remove(NEWS) else putLong(NEWS, upTo) }.apply()
    }

    /** Android's name for the certificate chosen for this server ("host:port"), and for no other. */
    fun certificate(c: Context, server: String): String? =
        prefs(c).takeIf { it.getString(CERTIFICATE_FOR, null) == server }?.getString(CERTIFICATE, null)

    fun setCertificate(c: Context, server: String?, alias: String?) {
        prefs(c).edit().apply {
            if (server == null || alias == null) remove(CERTIFICATE_FOR).remove(CERTIFICATE)
            else putString(CERTIFICATE_FOR, server).putString(CERTIFICATE, alias)
        }.apply()
    }

    fun bars(c: Context): Int? = prefs(c).takeIf { it.contains(BARS) }?.getInt(BARS, 0)

    fun setBars(c: Context, color: Int) {
        prefs(c).edit().putInt(BARS, color).apply()
    }
}
