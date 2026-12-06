package push

import (
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"net/url"
	"strings"
)

const (
	MaxEndpointBytes = 4 << 10
	authKeyBytes     = 16
)

func ValidateSubscription(s Subscription) error {
	u, err := url.Parse(s.Endpoint)
	if err != nil || len(s.Endpoint) > MaxEndpointBytes || u.Scheme != "https" || u.User != nil || u.Fragment != "" || (u.Port() != "" && u.Port() != "443") {
		return errors.New("invalid push endpoint")
	}

	host := strings.ToLower(u.Hostname())
	if host != "fcm.googleapis.com" && host != "web.push.apple.com" && host != "updates.push.services.mozilla.com" && !strings.HasSuffix(host, ".push.services.mozilla.com") {
		return errors.New("unsupported push provider")
	}

	public, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(s.P256dh, "="))
	if err != nil {
		return errors.New("invalid p256dh key")
	}

	if _, err := ecdh.P256().NewPublicKey(public); err != nil {
		return errors.New("invalid p256dh key")
	}

	auth, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(s.Auth, "="))
	if err != nil || len(auth) != authKeyBytes {
		return errors.New("invalid auth key")
	}

	return nil
}
