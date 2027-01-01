package app.opentodo.read

import android.content.Context

/**
 * What the page tells the app (web/src/appShell.ts). Only the main frame of the saved server reaches it (a web message
 * listener with that one origin), so an article's embedded page cannot. Unknown messages are ignored.
 */
object Bridge {
    /** What tells the web app that it can ask for another server, in the user agent. */
    const val SERVER_MARK = " Server/1"

    /** The person wants another server, from the demo or the sign-in page. */
    fun wantsServer(message: String): Boolean = Today.kind(message) == "server"

    fun receive(c: Context, message: String) {
        when (Today.kind(message)) {
            "today" -> Today.parse(message)?.let {
                Prefs.setToday(c, message)
                TodayWidget.refresh(c)
                WidgetServer.want(c)
            }
            "signed-out" -> forget(c)
        }
    }

    /** Signing out or changing server: the widget empties, and nothing is notified any more. */
    fun forget(c: Context) {
        News.off(c)
        Prefs.setToday(c, null)
        Prefs.setWidgetKey(c, null)
        TodayWidget.refresh(c)
    }
}
