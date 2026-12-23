package push

import (
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/push/pushtest"
)

func b64(t *testing.T, s string) []byte {
	t.Helper()
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The worked example of RFC 8291, section 5.
func TestTheExampleOfTheRFC(t *testing.T) {
	sender, err := ecdh.P256().NewPrivateKey(b64(t, "yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	if err != nil {
		t.Fatal(err)
	}
	body, err := sealWith([]byte("When I grow up, I want to be a watermelon"),
		b64(t, "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"),
		b64(t, "BTBZMqHH6r4Tts7J_aSIgg"), sender, b64(t, "DGv6ra1nlYgDCS1FRnbzlw"))
	if err != nil {
		t.Fatal(err)
	}
	want := "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPTpK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	if got := base64.RawURLEncoding.EncodeToString(body); got != want {
		t.Fatalf("body\n%s, want\n%s", got, want)
	}
}

func TestWrite(t *testing.T) {
	key, err := NewKey("yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw")
	if err != nil {
		t.Fatal(err)
	}
	there := pushtest.New()
	b := &Browser{Endpoint: "https://push.example.net/send/abc"}
	b.P256DH, b.Auth = there.Keys()
	now := time.Unix(1_800_000_000, 0)
	m, err := key.Write(b, []byte("hello"), "w1", time.Hour, now)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := there.Open(m.Body); err != nil || string(got) != "hello" {
		t.Fatalf("opened %q, %v", got, err)
	}
	if _, err := pushtest.New().Open(m.Body); err == nil {
		t.Fatal("another browser opened it")
	}
	claims, err := pushtest.Claims(m.Header.Get("Authorization"), key.Public())
	if err != nil || claims["aud"] != "https://push.example.net" || claims["sub"] != Contact || claims["exp"].(float64) != float64(now.Add(tokenLasts).Unix()) {
		t.Fatalf("claims %v, %v", claims, err)
	}
	if m.Header.Get("TTL") != "3600" || m.Header.Get("Topic") != "w1" {
		t.Fatalf("header %v", m.Header)
	}
	if _, err := key.Write(b, make([]byte, MaxPlaintext+1), "", 0, now); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("too large: %v", err)
	}
	for _, bad := range []Browser{{}, {P256DH: b.P256DH, Auth: "c2hvcnQ"}, {P256DH: "BAAA", Auth: b.Auth}} {
		if !errors.Is(bad.Check(), ErrBrowser) {
			t.Fatalf("accepted %+v", bad)
		}
	}
	if _, err := NewKey("short"); err == nil {
		t.Fatal("a short key")
	}
}
