package app.opentodo.read

import com.sun.net.httpserver.HttpsConfigurator
import com.sun.net.httpserver.HttpsParameters
import com.sun.net.httpserver.HttpsServer
import java.net.InetSocketAddress
import java.net.SocketTimeoutException
import java.net.UnknownHostException
import java.security.KeyStore
import java.security.PrivateKey
import java.security.cert.CertificateException
import java.security.cert.X509Certificate
import javax.net.ssl.KeyManagerFactory
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLHandshakeException
import javax.net.ssl.TrustManager
import javax.net.ssl.X509TrustManager
import org.junit.Assert.assertEquals
import org.junit.Test

class StatusCheckTest {
    @Test fun notReadWhenNotOk() = assertEquals(StatusCheck.Outcome.NOT_READ, StatusCheck.classify(404, null))

    @Test fun certificate() = assertEquals(StatusCheck.Outcome.UNTRUSTED, StatusCheck.classify(SSLHandshakeException("x")))

    @Test fun noAnswer() = assertEquals(StatusCheck.Outcome.NO_NETWORK, StatusCheck.classify(UnknownHostException("x")))

    @Test fun asksForACertificate() {
        assertEquals(StatusCheck.Outcome.CLIENT_CERT, StatusCheck.classify(SSLHandshakeException("x"), asked = true))
        assertEquals(StatusCheck.Outcome.CLIENT_CERT, StatusCheck.classify(400, null, asked = true))
        assertEquals(StatusCheck.Outcome.OK, StatusCheck.classify(200, """{"version":"1"}""", asked = true))
        assertEquals(StatusCheck.Outcome.NO_NETWORK, StatusCheck.classify(SocketTimeoutException("x"), asked = true))
        val untrusted = SSLHandshakeException("x").apply { initCause(CertificateException("x")) }
        assertEquals(StatusCheck.Outcome.UNTRUSTED, StatusCheck.classify(untrusted, asked = true))
    }

    @Test fun theServerOfACertificate() {
        assertEquals("read.example.com:443", ClientCert.server(java.net.URL("https://Read.example.com")))
        assertEquals("read.example.com:8443", ClientCert.server("read.example.com", 8443))
    }

    /** A server on this machine that takes only the test phone's certificate, and one that can do without. */
    @Test fun refusedWithoutTheCertificateAndLetInWithIt() {
        val phone = store("client").let {
            val alias = it.aliases().nextElement()
            val chain = it.getCertificateChain(alias).map { c -> c as X509Certificate }.toTypedArray()
            ClientCert.Offer(alias, it.getKey(alias, PASSWORD) as PrivateKey, chain)
        }
        server(required = true) { origin ->
            assertEquals(StatusCheck.Outcome.CLIENT_CERT, StatusCheck.run(origin, Trusting(null)))
            assertEquals(StatusCheck.Outcome.OK, StatusCheck.run(origin, Trusting(phone)))
        }
        server(required = false) { origin -> assertEquals(StatusCheck.Outcome.OK, StatusCheck.run(origin, Trusting(null))) }
        server(required = true) { origin -> assertEquals(StatusCheck.Outcome.UNTRUSTED, StatusCheck.run(origin, Offering(phone))) }
    }

    private class Trusting(offer: ClientCert.Offer?) : Offering(offer) {
        override fun trust() = arrayOf<TrustManager>(Anyone)
    }

    /** Whoever the other side is: the certificates here were made for these tests. */
    private object Anyone : X509TrustManager {
        override fun checkClientTrusted(chain: Array<out X509Certificate>?, authType: String?) = Unit
        override fun checkServerTrusted(chain: Array<out X509Certificate>?, authType: String?) = Unit
        override fun getAcceptedIssuers(): Array<X509Certificate> = emptyArray()
    }

    private fun store(name: String): KeyStore = KeyStore.getInstance("PKCS12").apply {
        StatusCheckTest::class.java.getResourceAsStream("/$name.p12").use { load(it, PASSWORD) }
    }

    private fun server(required: Boolean, visit: (String) -> Unit) {
        val keys = KeyManagerFactory.getInstance(KeyManagerFactory.getDefaultAlgorithm()).apply { init(store("server"), PASSWORD) }
        val tls = SSLContext.getInstance("TLS").apply { init(keys.keyManagers, arrayOf(Anyone), null) }
        val server = HttpsServer.create(InetSocketAddress("localhost", 0), 0)
        server.httpsConfigurator = object : HttpsConfigurator(tls) {
            override fun configure(params: HttpsParameters) {
                params.setSSLParameters(tls.defaultSSLParameters.apply { if (required) needClientAuth = true else wantClientAuth = true })
            }
        }
        server.createContext("/api/v1/status") { x ->
            val body = """{"version":"test"}""".toByteArray()
            x.sendResponseHeaders(200, body.size.toLong())
            x.responseBody.use { it.write(body) }
        }
        server.start()
        try { visit("https://localhost:${server.address.port}") } finally { server.stop(0) }
    }

    private companion object {
        val PASSWORD = "read".toCharArray()
    }
}
