package webpush

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

const (
	requestTimeout = 10 * time.Second
	connectTimeout = 5 * time.Second
)

func NewHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: connectTimeout}

	return &http.Client{Timeout: requestTimeout, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }, Transport: &http.Transport{
		TLSHandshakeTimeout: connectTimeout,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}

			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}

			for _, ip := range ips {
				if !ip.IP.IsGlobalUnicast() || ip.IP.IsPrivate() || ip.IP.IsLoopback() || ip.IP.IsLinkLocalUnicast() {
					return nil, errors.New("push endpoint must be public")
				}
			}

			for _, ip := range ips {
				conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port))
				if err == nil {
					return conn, nil
				}
			}

			return nil, errors.New("push endpoint unavailable")
		},
	}}
}
