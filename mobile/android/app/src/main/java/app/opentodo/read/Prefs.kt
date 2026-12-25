package app.opentodo.read

import android.content.Context

/** What the app keeps: the server's origin, the last five the page told it for the widget, its canvas's colour,
 * and the name of the certificate chosen for the server. */
object Prefs {
    private const val FILE = "read"
    private const val ORIGIN = "origin"
    private const val TODAY = "today"
    private const val BARS = "bars"
    private const val CERTIFICATE = "certificate"
    private const val CERTIFICATE_FOR = "certificateFor"

    private fun prefs(c: Context) = c.getSharedPreferences(FILE, Context.MODE_PRIVATE)

    fun origin(c: Context): String? = prefs(c).getString(ORIGIN, null)

    fun setOrigin(c: Context, origin: String?) {
        prefs(c).edit().apply {
            if (origin == null) remove(ORIGIN) else putString(ORIGIN, origin)
            // Another server's five are not this one's.
            remove(TODAY)
        }.apply()
    }

    fun today(c: Context): Today? = prefs(c).getString(TODAY, null)?.let { Today.parse(it) }

    fun setToday(c: Context, message: String?) {
        prefs(c).edit().apply { if (message == null) remove(TODAY) else putString(TODAY, message) }.apply()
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
