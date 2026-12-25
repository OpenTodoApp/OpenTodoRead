package app.opentodo.read

import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Intent
import android.net.Uri
import android.webkit.CookieManager
import android.webkit.URLUtil
import android.widget.Toast
import java.io.File
import java.net.HttpURLConnection
import java.net.URL
import java.util.UUID
import java.util.concurrent.Executors

/**
 * Saving a file the server sends (spec phone-app, "Saving a file from the app"), as OpenTodo's shell does: the web
 * view's download is fetched again with its cookies into the app's cache, the system's save dialog asks where it goes,
 * the file is copied there and deleted from the cache in every outcome. Only the saved server's own addresses are
 * fetched; no permission is needed. A file the page makes itself (`blob:`, a theme) cannot be fetched from here.
 */
class Saver(private val activity: Activity, private val request: Int) {
    private val io = Executors.newSingleThreadExecutor()
    private var pending: File? = null

    fun download(url: String, userAgent: String?, disposition: String?, mimeType: String?) {
        val dir = File(activity.cacheDir, "save")
        io.execute {
            val file = try {
                fetch(url, userAgent, dir)
            } catch (e: Exception) {
                null
            }
            activity.runOnUiThread {
                if (file == null) return@runOnUiThread failed()
                pending?.delete()
                pending = file
                val intent = Intent(Intent.ACTION_CREATE_DOCUMENT)
                    .addCategory(Intent.CATEGORY_OPENABLE)
                    .setType(mimeType?.takeIf { it.isNotBlank() } ?: "application/octet-stream")
                    .putExtra(Intent.EXTRA_TITLE, name(url, disposition, mimeType))
                try {
                    @Suppress("DEPRECATION")
                    activity.startActivityForResult(intent, request)
                } catch (e: ActivityNotFoundException) {
                    file.delete()
                    pending = null
                    failed()
                }
            }
        }
    }

    /** The save dialog's answer: the chosen document, or null when the person cancelled. */
    fun chosen(target: Uri?) {
        val file = pending ?: return
        pending = null
        if (target == null) { file.delete(); return }
        io.execute {
            val ok = try {
                activity.contentResolver.openOutputStream(target, "w")?.use { out -> file.inputStream().use { it.copyTo(out) } } != null
            } catch (e: Exception) {
                false
            }
            file.delete()
            if (!ok) activity.runOnUiThread { failed() }
        }
    }

    fun failed() {
        if (!activity.isFinishing) Toast.makeText(activity, R.string.save_failed, Toast.LENGTH_LONG).show()
    }

    private fun fetch(url: String, userAgent: String?, dir: File): File? {
        dir.mkdirs()
        val c = URL(url).openConnection() as HttpURLConnection
        ClientCert.secure(activity, c)
        c.instanceFollowRedirects = false
        c.connectTimeout = 15_000
        c.readTimeout = 60_000
        CookieManager.getInstance().getCookie(url)?.let { c.setRequestProperty("Cookie", it) }
        userAgent?.let { c.setRequestProperty("User-Agent", it) }
        try {
            if (c.responseCode != 200) return null
            val file = File(dir, UUID.randomUUID().toString())
            c.inputStream.use { input -> file.outputStream().use { input.copyTo(it) } }
            return file
        } finally {
            c.disconnect()
        }
    }

    companion object {
        /** The name the save dialog offers: the server's, kept to one plain segment. */
        fun name(url: String, disposition: String?, mimeType: String?): String = clean(URLUtil.guessFileName(url, disposition, mimeType))

        fun clean(name: String): String {
            val last = name.substringAfterLast('/').substringAfterLast('\\').filter { it >= ' ' && it !in '\u007f'..'\u009f' }.trim()
            return if (last.isEmpty() || last == "." || last == "..") "download" else last.take(200)
        }
    }
}
