package app.opentodo.read

import android.content.Context

/** The one thing the app keeps: the server's origin. */
object Prefs {
    private const val FILE = "read"
    private const val ORIGIN = "origin"

    fun origin(c: Context): String? = c.getSharedPreferences(FILE, Context.MODE_PRIVATE).getString(ORIGIN, null)

    fun setOrigin(c: Context, origin: String?) {
        c.getSharedPreferences(FILE, Context.MODE_PRIVATE).edit().apply {
            if (origin == null) remove(ORIGIN) else putString(ORIGIN, origin)
        }.apply()
    }
}
