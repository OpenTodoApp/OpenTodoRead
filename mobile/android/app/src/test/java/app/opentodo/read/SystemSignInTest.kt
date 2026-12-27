package app.opentodo.read

import java.net.URI
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class SystemSignInTest {
    /** The rules both apps share, which the iPhone app's SystemSignInTests read too. */
    private val rules = JSONObject(javaClass.classLoader!!.getResource("sign-in/system.json")!!.readText())
    private val server = rules.getString("server")
    private val state = rules.getString("state")
    private val verifier = rules.getJSONObject("challenge").getString("verifier")

    private fun each(key: String, check: (JSONObject) -> Unit) {
        val list = rules.getJSONArray(key)
        assertTrue(list.length() > 0)
        for (i in 0 until list.length()) check(list.getJSONObject(i))
    }

    @Test
    fun aChallengeIsTheVerifiersDigest() {
        assertEquals(rules.getJSONObject("challenge").getString("challenge"), SystemSignIn.challenge(verifier))
        val p = SystemSignIn.pending()
        assertEquals(43, p.verifier.length)
        assertNotEquals(p.state, SystemSignIn.pending().state)
        assertNotEquals(p.state, p.verifier)
    }

    @Test
    fun theStartRouteOpensInTheBrowser() {
        // Whose server it is, MainActivity.sameOrigin says before.
        assertTrue(SystemSignIn.isStart(URI("$server/api/v1/oidc/start").path))
        assertTrue(!SystemSignIn.isStart(URI("$server/api/v1/oidc/start/x").path))
        assertTrue(!SystemSignIn.isStart(URI("$server/api/v1/oidc/callback").path))
        assertEquals(rules.getString("startUrl"), SystemSignIn.startUrl(server, SystemSignIn.Pending(verifier, state)))
        assertEquals(rules.getString("errorUrl"), SystemSignIn.errorUrl(server, "sso_failed"))
    }

    @Test
    fun onlyTheAnswerToThisSignInCounts() = each("outcome") {
        val url = it.getString("url")
        val want = when (it.getString("outcome")) {
            "code" -> SystemSignIn.Outcome.Code(it.getString("value"))
            "error" -> SystemSignIn.Outcome.Error(it.getString("value"))
            "cancelled" -> SystemSignIn.Outcome.Cancelled
            else -> SystemSignIn.Outcome.Invalid
        }
        assertEquals(url, want, SystemSignIn.outcome(url, state))
    }

    @Test
    fun badEscapesAreRefused() {
        for (url in listOf("opentodoread://sso?%zz=1&state=st", "opentodoread://sso?state=st&code=%", "not an address"))
            assertEquals(url, SystemSignIn.Outcome.Invalid, SystemSignIn.outcome(url, state))
    }

    @Test
    fun bothAppsRunTheSameScript() {
        assertEquals(rules.getString("script"), SystemSignIn.redeemScript("abc", "ver"))
    }

    @Test
    fun itOpensInOneNamedBrowser() {
        val tabs = setOf("chrome", "firefox")
        assertEquals("firefox", SystemSignIn.browserFor("firefox", listOf("chrome", "firefox"), tabs))
        assertEquals("chrome", SystemSignIn.browserFor("plain", listOf("plain", "chrome"), tabs))
        assertEquals("firefox", SystemSignIn.browserFor(null, listOf("plain", "firefox"), tabs))
        assertEquals("plain", SystemSignIn.browserFor("plain", listOf("plain"), emptySet()))
        assertNull(SystemSignIn.browserFor(null, listOf("plain", "other"), emptySet()))
    }
}
