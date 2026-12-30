package app.opentodo.read

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.job.JobInfo
import android.app.job.JobParameters
import android.app.job.JobScheduler
import android.app.job.JobService
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import java.net.HttpURLConnection
import java.time.Duration
import kotlin.concurrent.thread
import org.json.JSONObject

/**
 * Notifications (OpenSpec: phone-app, "The apps notify"): what the person's watchers found and the new articles of the
 * sources they chose. Nobody stands between the phone and their server, so nothing is pushed: about every quarter of an
 * hour, when Android lets it, the app asks the server for what is new with the widget's key (`GET /api/v1/widget/news`)
 * and shows it. The page turns it on and off (web/src/notify/app.ts); it is off until then.
 */
object News {
    /** What tells the web app that this app can notify, in the user agent. */
    const val MARK = " Notify/1"
    private const val CHANNEL = "news"
    private const val JOB = 1
    private const val AT = "at"
    /** After days without a network: the last of them, not a flood. */
    internal const val MOST = 20

    /** What the page asks (`notify` in web/src/appShell.ts). */
    data class Want(val want: String, val tag: String)

    fun parse(message: String): Want? = try {
        JSONObject(message).takeIf { it.optInt("v") == 1 && it.optString("kind") == "notify" }
            ?.let { Want(it.optString("want"), it.optString("tag")) }
    } catch (e: Exception) {
        null
    }

    /** One notification: [open] is the address of what it is about, on the server; a new one with the same [tag] takes its place. */
    data class Notice(val title: String, val body: String, val tag: String, val open: String)

    /** What the server said: whether this phone is still to be notified, up to where, and what is new. */
    data class Said(val on: Boolean, val upTo: Long, val news: List<Notice>)

    /** Reads the server's answer; null when there is none to speak of, such as no network or an older server. */
    fun read(status: Int, body: String?): Said? = when {
        status == HttpURLConnection.HTTP_UNAUTHORIZED -> Said(false, 0, emptyList())
        status != HttpURLConnection.HTTP_OK || body == null -> null
        else -> try {
            val o = JSONObject(body)
            val a = o.getJSONArray("news")
            Said(o.getBoolean("on"), o.getLong("upTo"), (0 until a.length()).map { notice(a.getJSONObject(it)) }.takeLast(MOST))
        } catch (e: Exception) {
            null
        }
    }

    private fun notice(o: JSONObject): Notice {
        val about = listOf("watcher", "item", "source").first { o.has(it) }
        return Notice(o.getString("title").take(200), o.getString("body").take(500), o.getString("tag"), "/?$about=${o.get(about)}")
    }

    /** Whether Android lets Read notify. */
    fun allowed(c: Context): Boolean {
        val m = manager(c)
        return m.areNotificationsEnabled() && m.getNotificationChannel(CHANNEL)?.importance != NotificationManager.IMPORTANCE_NONE
    }

    /** Begins, from now on: false when the server cannot be asked. Blocking. */
    fun on(c: Context): Boolean {
        // A key of a sign-in that ended is forgotten by the first try, and made anew for the second.
        repeat(2) {
            if (!WidgetServer.key(c)) return false
            val said = WidgetServer.news(c, null)
            if (said?.on == true) {
                channel(c)
                Prefs.setNews(c, said.upTo)
                schedule(c)
                return true
            }
            if (Prefs.widgetKey(c) != null) return false
        }
        return false
    }

    fun off(c: Context) {
        Prefs.setNews(c, null)
        scheduler(c).cancel(JOB)
        manager(c).cancelAll()
    }

    /** Asks for what is new and shows it. Blocking. */
    @Synchronized
    fun ask(c: Context) {
        val after = Prefs.news(c) ?: return
        val origin = Prefs.origin(c) ?: return
        val said = WidgetServer.news(c, after) ?: return
        // Turned off, begun anew or on another server while it answered.
        if (Prefs.news(c) != after || Prefs.origin(c) != origin) return
        if (!said.on) return off(c)
        Prefs.setNews(c, said.upTo)
        said.news.forEach { show(c, origin, it) }
    }

    /** Asks the server as [ask] does, then shows a notification: both halves of the way work. Blocking. */
    fun test(c: Context): Boolean {
        val origin = Prefs.origin(c) ?: return false
        if (WidgetServer.news(c, null)?.on != true) return false
        show(c, origin, Notice(c.getString(R.string.app_name), c.getString(R.string.notice_test), "test", "/"))
        return true
    }

    /** The person is looking at what a notification was about. */
    fun seen(c: Context, tag: String) = manager(c).cancel(tag, 0)

    /** Android forgets what was planned when the person stops the app: opening it plans again. */
    fun resume(c: Context) {
        if (Prefs.news(c) != null && scheduler(c).getPendingJob(JOB) == null) schedule(c)
    }

    private fun schedule(c: Context) {
        scheduler(c).schedule(
            JobInfo.Builder(JOB, ComponentName(c, NewsJob::class.java))
                .setPeriodic(JobInfo.getMinPeriodMillis())
                .setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY)
                .setPersisted(true)
                .build(),
        )
    }

    private fun show(c: Context, origin: String, n: Notice) {
        channel(c)
        val m = manager(c)
        val now = System.currentTimeMillis()
        // In place of a recent one it is quiet, as in the browser (web/public/sw.js); after an hour it is news again.
        val since = m.activeNotifications.firstOrNull { it.tag == n.tag }?.notification?.extras?.getLong(AT)
            ?.takeIf { now - it in 0 until Duration.ofHours(1).toMillis() }
        val open = Intent(c, MainActivity::class.java).setAction(Intent.ACTION_VIEW).setData(Uri.parse(origin + n.open))
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        val shown = Notification.Builder(c, CHANNEL)
            .setSmallIcon(R.drawable.ic_notice)
            .setColor(c.getColor(R.color.notice))
            .setContentTitle(n.title)
            .setContentText(n.body)
            .setStyle(Notification.BigTextStyle().bigText(n.body))
            .setContentIntent(PendingIntent.getActivity(c, 0, open, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT))
            .setAutoCancel(true)
            .setOnlyAlertOnce(since != null)
            .addExtras(Bundle().apply { putLong(AT, since ?: now) })
            .build()
        m.notify(n.tag, 0, shown)
    }

    private fun channel(c: Context) =
        manager(c).createNotificationChannel(NotificationChannel(CHANNEL, c.getString(R.string.notice_channel), NotificationManager.IMPORTANCE_DEFAULT))

    private fun manager(c: Context) = c.getSystemService(NotificationManager::class.java)
    private fun scheduler(c: Context) = c.getSystemService(JobScheduler::class.java)
}

/** Android's moment to ask: about every quarter of an hour with a network, later for a phone at rest. */
class NewsJob : JobService() {
    override fun onStartJob(p: JobParameters): Boolean {
        thread {
            News.ask(applicationContext)
            jobFinished(p, false)
        }
        return true
    }

    /** Android wants its time back: what is under way ends by itself within seconds, the rest is for the next time. */
    override fun onStopJob(p: JobParameters) = false
}
