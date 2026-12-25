package app.opentodo.read

import android.annotation.SuppressLint
import android.content.ActivityNotFoundException
import android.content.Intent
import android.graphics.Color
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.util.TypedValue
import android.view.Gravity
import android.view.View
import android.webkit.ClientCertRequest
import android.webkit.ValueCallback
import android.webkit.WebChromeClient
import android.webkit.WebResourceError
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.Button
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.TextView
import androidx.activity.ComponentActivity
import androidx.activity.OnBackPressedCallback
import androidx.webkit.WebViewCompat
import androidx.webkit.WebViewFeature
import java.net.URL
import kotlin.concurrent.thread

/**
 * The app: the person's own Read server in a full-screen web view, as OpenTodo's shell does with OpenTodo. The web app
 * is the whole engine (its phone frame, its offline copy, its share sheet); the app adds what only an app can: a place
 * in the phone's share menu, the Back gesture, and staying on the one server it was given (other addresses open in the
 * browser). When the server does not answer, a page says so with Try again and Change server. The page tells the app
 * today's five for the home-screen widget (Bridge), and the widget's rows open their article here.
 */
class MainActivity : ComponentActivity() {
    private lateinit var web: WebView
    private lateinit var origin: String
    private lateinit var failed: View
    private lateinit var reason: TextView
    private lateinit var choose: Button
    /** The server wants the phone's certificate, and has none or not a good one: the page says so until tried again. */
    private var refused = false
    private lateinit var root: FrameLayout
    private var choosing: ValueCallback<Array<Uri>>? = null
    private val saver = Saver(this, SAVE)

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (intent?.action == CHANGE_SERVER) return changeServer()
        origin = Prefs.origin(this) ?: return changeServer()

        web = WebView(this).apply {
            setBackgroundColor(Color.TRANSPARENT)
            settings.javaScriptEnabled = true
            settings.domStorageEnabled = true
            settings.allowFileAccess = false
            settings.allowContentAccess = false
            settings.setSupportMultipleWindows(false)
            // Two fingers zoom only if the page lets them (its viewport, web/src/theme/zoom.ts); no +/- buttons.
            settings.builtInZoomControls = true
            settings.displayZoomControls = false
            settings.userAgentString = settings.userAgentString + " OpenTodoRead-Android/" + appVersion()
            webViewClient = Client()
            webChromeClient = Chrome()
            // A file the server sends (OPML, the memory's export, a backup) goes to the save dialog; nothing from
            // another site, and a file the page makes itself cannot be fetched from here.
            setDownloadListener { url, userAgent, disposition, mimeType, _ ->
                val u = Uri.parse(url)
                when {
                    sameOrigin(u) -> saver.download(url, userAgent, disposition, mimeType)
                    else -> saver.failed()
                }
            }
        }
        // The bridge: only the saved server's own page, in the main frame, reaches it.
        if (WebViewFeature.isFeatureSupported(WebViewFeature.WEB_MESSAGE_LISTENER)) {
            WebViewCompat.addWebMessageListener(web, "ReadApp", setOf(origin)) { _, message, _, isMainFrame, _ ->
                if (!isMainFrame) return@addWebMessageListener
                val data = message.data ?: return@addWebMessageListener
                Haptic.parse(data, Build.VERSION.SDK_INT)?.let { web.performHapticFeedback(it) }
                    ?: Bars.parse(data)?.let { color ->
                        Prefs.setBars(this, color)
                        Bars.apply(window, root, color)
                    } ?: Bridge.receive(applicationContext, data)
            }
        }
        failed = unreachable()
        root = FrameLayout(this).apply {
            addView(web)
            addView(failed)
            // The web app draws under nothing: the system bars keep their room, in the canvas's colour.
            setOnApplyWindowInsetsListener { v, insets ->
                @Suppress("DEPRECATION")
                v.setPadding(0, insets.systemWindowInsetTop, 0, insets.systemWindowInsetBottom)
                insets
            }
        }
        setContentView(root)
        // The page's colour from the last time, so the bars are right before it draws.
        Prefs.bars(this)?.let { Bars.apply(window, root, it) }
        onBackPressedDispatcher.addCallback(this, object : OnBackPressedCallback(true) {
            override fun handleOnBackPressed() = back()
        })
        if (savedInstanceState != null) web.restoreState(savedInstanceState)
        else web.loadUrl(opened(intent) ?: "$origin/")
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        if (intent.action == CHANGE_SERVER) return changeServer()
        opened(intent)?.let { web.loadUrl(it) }
    }

    override fun onSaveInstanceState(outState: Bundle) {
        super.onSaveInstanceState(outState)
        if (::web.isInitialized) web.saveState(outState)
    }

    /** Back goes back in the web app (an open article, the sources page), then leaves the app. */
    private fun back() {
        if (::web.isInitialized && web.canGoBack()) web.goBack() else finish()
    }

    @Deprecated("The platform's file chooser answers here; kept on the platform API (no result contract needed for one chooser).")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode == SAVE) return saver.chosen(if (resultCode == RESULT_OK) data?.data else null)
        if (requestCode != PICK) return
        choosing?.onReceiveValue(WebChromeClient.FileChooserParams.parseResult(resultCode, data))
        choosing = null
    }

    /** The address an intent opens: a page shared from another app (the web app's share address), or an article of
     * this server from the widget. */
    private fun opened(i: Intent?): String? = when (i?.action) {
        Intent.ACTION_SEND -> ShareLink.of(origin, i.getStringExtra(Intent.EXTRA_SUBJECT), i.getStringExtra(Intent.EXTRA_TEXT))
        Intent.ACTION_VIEW -> i.data?.takeIf { sameOrigin(it) }?.toString()
        else -> null
    }

    private fun changeServer() {
        Bridge.forget(applicationContext)
        ClientCert.forget(applicationContext)
        startActivity(Intent(this, SetupActivity::class.java))
        finish()
    }

    private fun appVersion(): String = try {
        packageManager.getPackageInfo(packageName, 0).versionName ?: "dev"
    } catch (e: Exception) {
        "dev"
    }

    private inner class Client : WebViewClient() {
        override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
            val url = request.url
            if (sameOrigin(url)) return false
            // The player of a video, in its frame: the server's policy says which may load (frame-src).
            if (!request.isForMainFrame && url.scheme == "https") return false
            // Every other address opens outside: the browser for the web, the mail app for mailto.
            if (url.scheme in setOf("https", "http", "mailto")) {
                try {
                    startActivity(Intent(Intent.ACTION_VIEW, url).addCategory(Intent.CATEGORY_BROWSABLE))
                } catch (e: ActivityNotFoundException) {
                    // Nothing can open it: stay.
                }
            }
            return true
        }

        override fun onPageFinished(view: WebView, url: String) {
            if (!refused && sameOrigin(Uri.parse(url))) failed.visibility = View.GONE
        }

        /** Asked once by each server until the app closes: the web view keeps the answer. */
        override fun onReceivedClientCertRequest(view: WebView, request: ClientCertRequest) {
            ClientCert.answer(this@MainActivity, request)
            if (ClientCert.server(request.host, request.port) == ClientCert.server(URL(origin))) checkCertificate()
        }

        override fun onReceivedError(view: WebView, request: WebResourceRequest, error: WebResourceError) {
            // The web app's offline copy answers when it can; only a page that could not open at all shows this.
            if (request.isForMainFrame) failed.visibility = View.VISIBLE
        }
    }

    /**
     * Whether the server takes the certificate, or can do without. A refusal reaches the web view in many ways, and not
     * at all when the web app opens from its offline copy, so the app asks the server itself.
     */
    private fun checkCertificate() {
        thread {
            val offer = ClientCert.offer(this, ClientCert.server(URL(origin)))
            if (StatusCheck.run(origin, Offering(offer)) != StatusCheck.Outcome.CLIENT_CERT) return@thread
            runOnUiThread {
                refused = true
                reason.setText(if (offer != null) R.string.certificate_refused else R.string.certificate_needed)
                choose.visibility = View.VISIBLE
                failed.visibility = View.VISIBLE
            }
        }
    }

    /** Loads the page again; the web view forgets its answer to a server that asked for a certificate. */
    private fun again() {
        refused = false
        reason.setText(R.string.unreachable)
        choose.visibility = View.GONE
        WebView.clearClientCertPreferences { if (!isDestroyed) web.reload() }
    }

    private inner class Chrome : WebChromeClient() {
        override fun onShowFileChooser(view: WebView, callback: ValueCallback<Array<Uri>>, params: FileChooserParams): Boolean {
            choosing?.onReceiveValue(null)
            choosing = callback
            return try {
                @Suppress("DEPRECATION")
                startActivityForResult(params.createIntent(), PICK)
                true
            } catch (e: ActivityNotFoundException) {
                choosing = null
                false
            }
        }
    }

    private fun sameOrigin(url: Uri): Boolean {
        val o = Uri.parse(origin)
        val port = { u: Uri -> if (u.port != -1) u.port else if (u.scheme == "https") 443 else 80 }
        return url.scheme == o.scheme && url.host.equals(o.host, ignoreCase = true) && port(url) == port(o)
    }

    /** What shows when the server does not answer: the reason, Try again, Change server. */
    private fun unreachable(): View {
        val dp = { v: Int -> TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, v.toFloat(), resources.displayMetrics).toInt() }
        return LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER
            setPadding(dp(24), dp(24), dp(24), dp(24))
            val bg = TypedValue()
            theme.resolveAttribute(android.R.attr.windowBackground, bg, true)
            setBackgroundResource(bg.resourceId)
            isClickable = true
            visibility = View.GONE
            reason = TextView(context).apply {
                setText(R.string.unreachable)
                setTextSize(TypedValue.COMPLEX_UNIT_SP, 20f)
                gravity = Gravity.CENTER
                setPadding(0, 0, 0, dp(8))
            }
            addView(reason)
            addView(TextView(context).apply {
                text = origin
                gravity = Gravity.CENTER
                setPadding(0, 0, 0, dp(24))
            })
            choose = Button(context).apply {
                setText(R.string.certificate_choose)
                minHeight = dp(48)
                visibility = View.GONE
                setOnClickListener { ClientCert.choose(this@MainActivity, origin) { again() } }
            }
            addView(choose)
            addView(Button(context).apply {
                setText(R.string.try_again)
                minHeight = dp(48)
                setOnClickListener { again() }
            })
            addView(Button(context).apply {
                setText(R.string.change_server)
                minHeight = dp(48)
                setOnClickListener { changeServer() }
            })
        }
    }

    companion object {
        /** The launcher's long-press shortcut. */
        const val CHANGE_SERVER = "app.opentodo.read.CHANGE_SERVER"
        private const val PICK = 1
        private const val SAVE = 2
    }
}
