package app.opentodo.read

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class ShareLinkTest {
    private val o = "https://read.example.com"

    @Test fun titleAndLink() = assertEquals(
        "$o/share?title=Le%20api&text=https%3A%2F%2Fwww.ilpost.it%2Fapi",
        ShareLink.of(o, "Le api", "https://www.ilpost.it/api"),
    )

    @Test fun onlyText() = assertEquals("$o/share?text=guarda%20https%3A%2F%2Fgo.dev", ShareLink.of(o, null, " guarda https://go.dev "))

    @Test fun nothingShared() = assertNull(ShareLink.of(o, " ", null))
}
