// Package push writes Web Push messages, as OpenTodo does (its internal/push): encrypted for one browser (RFC 8291,
// aes128gcm) and signed with the server's own key (VAPID, RFC 8292), on the standard library alone. Whoever sends them
// uses internal/outbound.
package push

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// recordSize is the aes128gcm record size used for every message (RFC 8188 rs).
const recordSize = 4096

// MaxPlaintext is the longest message: a record without the padding delimiter and the 16-byte tag.
const MaxPlaintext = recordSize - 17

// ErrTooLarge says that a message is longer than MaxPlaintext.
var ErrTooLarge = errors.New("the push message is too large")

// ErrBrowser says that what a browser gave to be sent messages at cannot be used.
var ErrBrowser = errors.New("not a browser's push subscription")

// Contact is who a push service can write to about this software (VAPID's "sub"). It is the project, not the owner: the
// service need not learn whose server this is.
const Contact = "https://github.com/OpenTodoApp/OpenTodoRead"

// tokenLasts is the lifetime of a signature (RFC 8292 allows up to 24 hours).
const tokenLasts = 12 * time.Hour

// Browser is where one browser receives messages, as its PushSubscription says: an address at its maker's push service
// and the keys to encrypt for it.
type Browser struct {
	Endpoint     string
	P256DH, Auth string // base64url
}

func decode(s string) ([]byte, error) {
	for len(s) > 0 && s[len(s)-1] == '=' {
		s = s[:len(s)-1]
	}
	return base64.RawURLEncoding.DecodeString(s)
}

func (b *Browser) keys() (p256dh, auth []byte, err error) {
	if p256dh, err = decode(b.P256DH); err != nil {
		return nil, nil, ErrBrowser
	}
	if auth, err = decode(b.Auth); err != nil || len(auth) != 16 {
		return nil, nil, ErrBrowser
	}
	if _, err := ecdh.P256().NewPublicKey(p256dh); err != nil {
		return nil, nil, ErrBrowser
	}
	return p256dh, auth, nil
}

// Check says whether messages can be written for the browser. Its address is for the sender to check.
func (b *Browser) Check() error {
	_, _, err := b.keys()
	return err
}

// Key signs this server's messages; browsers accept only those signed with the key they were given.
type Key struct {
	priv *ecdsa.PrivateKey
	pub  string
}

// NewKey reads the signing key from 32 random bytes, as store.Secret writes them.
func NewKey(secret string) (*Key, error) {
	raw, err := base64.RawURLEncoding.DecodeString(secret)
	if err != nil {
		return nil, fmt.Errorf("push key: %w", err)
	}
	priv, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), raw)
	if err != nil {
		return nil, fmt.Errorf("push key: %w", err)
	}
	pub, err := priv.PublicKey.Bytes()
	if err != nil {
		return nil, fmt.Errorf("push key: %w", err)
	}
	return &Key{priv: priv, pub: base64.RawURLEncoding.EncodeToString(pub)}, nil
}

// Public is what a browser is given as applicationServerKey.
func (k *Key) Public() string { return k.pub }

// Message is what to send a browser: Body, encrypted for it, to POST with Header at its address.
type Message struct {
	Header http.Header
	Body   []byte
}

// Write encrypts plaintext for a browser and signs it. The service keeps it for ttl while the device is off; a later message with the same topic
// (up to 32 letters, digits, - or _) takes its place there.
func (k *Key) Write(b *Browser, plaintext []byte, topic string, ttl time.Duration, now time.Time) (*Message, error) {
	p256dh, auth, err := b.keys()
	if err != nil {
		return nil, err
	}
	body, err := seal(plaintext, p256dh, auth)
	if err != nil {
		return nil, err
	}
	signed, err := k.authorization(b.Endpoint, now)
	if err != nil {
		return nil, err
	}
	h := http.Header{"Content-Type": {"application/octet-stream"}, "Content-Encoding": {"aes128gcm"},
		"Ttl": {strconv.Itoa(int(ttl / time.Second))}, "Urgency": {"normal"}, "Authorization": {signed}}
	if topic != "" {
		h.Set("Topic", topic)
	}
	return &Message{Header: h, Body: body}, nil
}

// authorization is the Authorization header for a message to endpoint: "vapid t=<ES256 JWT>, k=<public key>".
func (k *Key) authorization(endpoint string, now time.Time) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", ErrBrowser
	}
	claims, err := json.Marshal(map[string]any{"aud": u.Scheme + "://" + u.Host, "exp": now.Add(tokenLasts).Unix(), "sub": Contact})
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	signing := enc.EncodeToString([]byte(`{"typ":"JWT","alg":"ES256"}`)) + "." + enc.EncodeToString(claims)
	digest := sha256.Sum256([]byte(signing))
	r, s, err := ecdsa.Sign(rand.Reader, k.priv, digest[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64) // R || S, each padded to 32 bytes (JWS ES256)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return "vapid t=" + signing + "." + enc.EncodeToString(sig) + ", k=" + k.pub, nil
}

// seal encrypts plaintext for one subscription with a fresh ephemeral key
// and salt (RFC 8291 "aes128gcm" content coding). p256dh is the subscription's
// uncompressed public key, auth its 16-byte authentication secret.
func seal(plaintext, p256dh, auth []byte) ([]byte, error) {
	eph, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	return sealWith(plaintext, p256dh, auth, eph, salt)
}

// pointSize is the length of an uncompressed P-256 public key.
const pointSize = 65

// sealWith is seal with the ephemeral key and salt supplied (test vectors).
func sealWith(plaintext, p256dh, auth []byte, as *ecdh.PrivateKey, salt []byte) ([]byte, error) {
	if len(plaintext) > MaxPlaintext {
		return nil, ErrTooLarge
	}
	if len(auth) != 16 {
		return nil, errors.New("push: auth secret must be 16 bytes")
	}
	if len(salt) != 16 {
		return nil, errors.New("push: salt must be 16 bytes")
	}
	ua, err := ecdh.P256().NewPublicKey(p256dh)
	if err != nil {
		return nil, fmt.Errorf("push: bad p256dh key: %w", err)
	}
	secret, err := as.ECDH(ua)
	if err != nil {
		return nil, err
	}
	cek, nonce, err := deriveKeys(secret, p256dh, as.PublicKey().Bytes(), auth, salt)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	// One record, the last: plaintext followed by the 0x02 delimiter, no padding.
	record := append(append(make([]byte, 0, len(plaintext)+1), plaintext...), 0x02)
	asPub := as.PublicKey().Bytes()
	header := make([]byte, 0, 16+4+1+pointSize)
	header = append(header, salt...)
	header = binary.BigEndian.AppendUint32(header, recordSize)
	header = append(header, pointSize)
	header = append(header, asPub...)
	return gcm.Seal(header, nonce, record, nil), nil
}

// deriveKeys implements the RFC 8291 section 3.4 key schedule from the ECDH
// shared secret and both public keys; decryption (tests) uses it unchanged.
func deriveKeys(secret, uaPub, asPub, auth, salt []byte) (cek, nonce []byte, err error) {
	// key_info = "WebPush: info" || 0x00 || ua_public || as_public
	info := "WebPush: info\x00" + string(uaPub) + string(asPub)
	ikm, err := hkdf.Key(sha256.New, secret, auth, info, 32)
	if err != nil {
		return nil, nil, err
	}
	if cek, err = hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16); err != nil {
		return nil, nil, err
	}
	if nonce, err = hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12); err != nil {
		return nil, nil, err
	}
	return cek, nonce, nil
}
