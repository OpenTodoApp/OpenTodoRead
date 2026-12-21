package app.opentodo.read

import java.net.UnknownHostException
import javax.net.ssl.SSLHandshakeException
import org.junit.Assert.assertEquals
import org.junit.Test

class StatusCheckTest {
    @Test fun notReadWhenNotOk() = assertEquals(StatusCheck.Outcome.NOT_READ, StatusCheck.classify(404, null))

    @Test fun certificate() = assertEquals(StatusCheck.Outcome.UNTRUSTED, StatusCheck.classify(SSLHandshakeException("x")))

    @Test fun noAnswer() = assertEquals(StatusCheck.Outcome.NO_NETWORK, StatusCheck.classify(UnknownHostException("x")))
}
