package app.opentodo.read

import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Intent
import android.graphics.Typeface
import android.net.Uri
import android.os.Bundle
import android.text.InputType
import android.util.TypedValue
import android.view.Gravity
import android.view.View
import android.view.inputmethod.EditorInfo
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.TextView
import java.net.URL
import kotlin.concurrent.thread

/**
 * The first start, as OpenTodo's: the server's address (https, or http only on the home network, said so), checked
 * against Read's status before it is kept. Drawn with the platform's views: the app has no dependency.
 */
class SetupActivity : Activity() {
    private lateinit var field: EditText
    private lateinit var note: TextView
    private lateinit var connect: Button
    /** Shows when the server asks for the phone's certificate. */
    private lateinit var choose: Button

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val dp = { v: Int -> TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, v.toFloat(), resources.displayMetrics).toInt() }
        val title = TextView(this).apply {
            setText(R.string.setup_title)
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 28f)
            typeface = Typeface.create(Typeface.SERIF, Typeface.NORMAL)
        }
        val body = TextView(this).apply {
            setText(R.string.setup_body)
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 16f)
            setPadding(0, dp(8), 0, dp(24))
        }
        val label = TextView(this).apply {
            setText(R.string.setup_address)
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 14f)
        }
        field = EditText(this).apply {
            id = R.id.address
            hint = "read.example.com"
            inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI
            imeOptions = EditorInfo.IME_ACTION_GO
            isSingleLine = true
            Prefs.origin(this@SetupActivity)?.let { setText(it) }
            setOnEditorActionListener { _, action, _ -> (action == EditorInfo.IME_ACTION_GO).also { if (it) check() } }
        }
        label.labelFor = field.id
        note = TextView(this).apply {
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 14f)
            setPadding(0, dp(8), 0, dp(16))
            accessibilityLiveRegion = TextView.ACCESSIBILITY_LIVE_REGION_POLITE
        }
        connect = Button(this).apply {
            setText(R.string.setup_connect)
            minHeight = dp(48)
            setOnClickListener { check() }
        }
        choose = Button(this).apply {
            setText(R.string.certificate_choose)
            minHeight = dp(48)
            visibility = View.GONE
        }
        // The public demo: Read with sample sources, no account, emptied every day.
        val demo = Button(this, null, android.R.attr.borderlessButtonStyle).apply {
            setText(R.string.setup_demo)
            minHeight = dp(48)
            setOnClickListener {
                field.setText(DEMO)
                check()
            }
        }
        // Google Play asks a news app to say how to reach its makers: here before any server is chosen.
        val contact = Button(this, null, android.R.attr.borderlessButtonStyle).apply {
            setText(R.string.setup_contact)
            minHeight = dp(48)
            setOnClickListener {
                try {
                    startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(CONTACT)))
                } catch (e: ActivityNotFoundException) {
                    note.text = CONTACT
                }
            }
        }
        val root = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(dp(24), dp(24), dp(24), dp(24))
            listOf(title, body, label, field, note, choose, connect, demo, contact).forEach { addView(it) }
            setOnApplyWindowInsetsListener { v, insets ->
                @Suppress("DEPRECATION")
                v.setPadding(dp(24), dp(24) + insets.systemWindowInsetTop, dp(24), dp(24) + insets.systemWindowInsetBottom)
                insets
            }
        }
        setContentView(root)
    }

    private fun check() {
        choose.visibility = View.GONE
        when (val r = ServerAddress.parse(field.text.toString())) {
            ServerAddress.Result.Invalid -> note.setText(R.string.setup_invalid)
            is ServerAddress.Result.NeedsHttps -> note.text = getString(R.string.setup_needs_https, r.suggestion)
            is ServerAddress.Result.Ok -> {
                note.setText(if (r.insecure) R.string.setup_insecure else R.string.setup_checking)
                connect.isEnabled = false
                thread {
                    val offer = ClientCert.offer(this, ClientCert.server(URL(r.origin)))
                    val outcome = StatusCheck.run(r.origin, Offering(offer))
                    runOnUiThread {
                        connect.isEnabled = true
                        when (outcome) {
                            StatusCheck.Outcome.OK -> {
                                Prefs.setOrigin(this, r.origin)
                                startActivity(Intent(this, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP))
                                finish()
                            }
                            StatusCheck.Outcome.NO_NETWORK -> note.setText(R.string.setup_no_network)
                            StatusCheck.Outcome.UNTRUSTED -> note.setText(R.string.setup_untrusted)
                            StatusCheck.Outcome.CLIENT_CERT -> {
                                note.setText(if (offer != null) R.string.certificate_refused else R.string.certificate_needed)
                                choose.visibility = View.VISIBLE
                                choose.setOnClickListener { ClientCert.choose(this, r.origin) { check() } }
                            }
                            StatusCheck.Outcome.NOT_READ -> note.setText(R.string.setup_not_read)
                        }
                    }
                }
            }
        }
    }

    companion object {
        const val DEMO = "https://demo-read.open-todo.app"
        const val CONTACT = "https://read.open-todo.app/contact/"
    }
}
