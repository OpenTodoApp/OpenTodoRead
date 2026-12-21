package mail

import (
	"net"
	"strings"
)

// servers are the IMAP servers of the common providers, by the domain of the address.
var servers = map[string]string{
	"gmail.com": "imap.gmail.com", "googlemail.com": "imap.gmail.com",
	"outlook.com": "outlook.office365.com", "hotmail.com": "outlook.office365.com", "live.com": "outlook.office365.com",
	"hotmail.it": "outlook.office365.com", "outlook.it": "outlook.office365.com", "msn.com": "outlook.office365.com",
	"icloud.com": "imap.mail.me.com", "me.com": "imap.mail.me.com", "mac.com": "imap.mail.me.com",
	"yahoo.com": "imap.mail.yahoo.com", "yahoo.it": "imap.mail.yahoo.com", "aol.com": "imap.aol.com",
	"fastmail.com": "imap.fastmail.com", "fastmail.fm": "imap.fastmail.com",
	"mailbox.org": "imap.mailbox.org", "posteo.de": "posteo.de", "posteo.net": "posteo.de",
	"gmx.com": "imap.gmx.com", "gmx.net": "imap.gmx.net", "gmx.de": "imap.gmx.net", "web.de": "imap.web.de",
	"libero.it": "imapmail.libero.it", "virgilio.it": "in.virgilio.it", "tiscali.it": "imap.tiscali.it",
	"zoho.com": "imap.zoho.com", "yandex.com": "imap.yandex.com", "protonmail.com": "127.0.0.1:1143",
	"proton.me": "127.0.0.1:1143", "pm.me": "127.0.0.1:1143",
}

// Server guesses the IMAP server of an address: a known provider's, else imap. and the domain, on port 993.
// Proton needs its Bridge, which listens on this machine.
func Server(address string) string {
	_, domain, ok := strings.Cut(strings.ToLower(strings.TrimSpace(address)), "@")
	if !ok || domain == "" {
		return ""
	}
	host := servers[domain]
	if host == "" {
		host = "imap." + domain
	}
	return WithPort(host)
}

// WithPort adds port 993 to a host that names none.
func WithPort(host string) string {
	host = strings.TrimSpace(host)
	if _, _, err := net.SplitHostPort(host); err == nil || host == "" {
		return host
	}
	return net.JoinHostPort(host, "993")
}
