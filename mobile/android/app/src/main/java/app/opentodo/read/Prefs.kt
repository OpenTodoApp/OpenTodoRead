package app.opentodo.read

import android.content.Context

/** What the app keeps: the server's origin, and the last five the page told it for the widget. */
object Prefs {
    private const val FILE = "read"
    private const val ORIGIN = "origin"
    private const val TODAY = "today"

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
}
