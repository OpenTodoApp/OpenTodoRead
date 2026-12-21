package app.opentodo.read

import org.junit.Assert.assertEquals
import org.junit.Test

/** The address rules, the same as OpenTodo's app: https anywhere, http only at home and said so. */
class ServerAddressTest {
    @Test fun httpsByDefault() =
        assertEquals(ServerAddress.Result.Ok("https://read.example.com", false), ServerAddress.parse(" read.example.com/ "))

    @Test fun portKept() =
        assertEquals(ServerAddress.Result.Ok("https://read.example.com:8443", false), ServerAddress.parse("https://read.example.com:8443"))

    @Test fun httpAtHome() =
        assertEquals(ServerAddress.Result.Ok("http://192.168.1.4:8080", true), ServerAddress.parse("http://192.168.1.4:8080"))

    @Test fun httpOverTheInternetNeedsHttps() =
        assertEquals(ServerAddress.Result.NeedsHttps("https://read.example.com"), ServerAddress.parse("http://read.example.com"))

    @Test fun notAnAddress() {
        for (s in listOf("", "read example", "ftp://read.example.com", "https://a@read.example.com", "https://read.example.com/x"))
            assertEquals(s, ServerAddress.Result.Invalid, ServerAddress.parse(s))
    }
}
