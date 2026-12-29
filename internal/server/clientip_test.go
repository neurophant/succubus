// SPDX-License-Identifier: MIT

package server

import (
	"crypto/tls"
	"net/http"
	"net/netip"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestScheme(t *testing.T) {
	trusted := []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}
	for _, tc := range []struct {
		name   string
		remote string
		header http.Header
		tls    bool
		want   string
	}{
		{name: "a connection in the clear", remote: "198.51.100.5:4000", want: "http"},
		{name: "a connection of TLS", remote: "198.51.100.5:4000", tls: true, want: "https"},
		{name: "a trusted proxy reporting https", remote: "127.0.0.1:8000", header: http.Header{"X-Forwarded-Proto": {"https"}}, want: "https"},
		{name: "a chain of proxies whose first saw https", remote: "127.0.0.1:8000", header: http.Header{"X-Forwarded-Proto": {"https, http"}}, want: "https"},
		{name: "a trusted proxy reporting http", remote: "127.0.0.1:8000", header: http.Header{"X-Forwarded-Proto": {"http"}}, want: "http"},
		{name: "a client that is not trusted saying https", remote: "198.51.100.5:4000", header: http.Header{"X-Forwarded-Proto": {"https"}}, want: "http"},
		{name: "a trusted proxy saying what is no scheme", remote: "127.0.0.1:8000", header: http.Header{"X-Forwarded-Proto": {"javascript"}}, want: "http"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &http.Request{RemoteAddr: tc.remote, Header: tc.header}
			if tc.tls {
				r.TLS = &tls.ConnectionState{}
			}
			assert.Equal(t, tc.want, scheme(r, trusted))
		})
	}
}

func TestClientIP(t *testing.T) {
	// The loopback of both families and one private network are the trusted proxies.
	trusted := []netip.Prefix{
		netip.MustParsePrefix("127.0.0.1/32"),
		netip.MustParsePrefix("::1/128"),
		netip.MustParsePrefix("10.0.0.0/8"),
	}
	for _, tc := range []struct {
		name   string
		remote string
		header http.Header
		want   string
	}{
		{
			name:   "the address of the connection",
			remote: "203.0.113.7:40000",
			want:   "203.0.113.7",
		},
		{
			name:   "an address of the other family",
			remote: "[2001:db8::1]:40000",
			want:   "2001:db8::1",
		},
		{
			name:   "an address of the one family written in the other",
			remote: "[::ffff:203.0.113.7]:40000",
			want:   "203.0.113.7",
		},
		{
			name:   "the address a trusted proxy reports in X-Real-IP",
			remote: "127.0.0.1:8000",
			header: http.Header{"X-Real-Ip": {"198.51.100.5"}},
			want:   "198.51.100.5",
		},
		{
			name:   "the chain of proxies, read from its end past the trusted ones",
			remote: "127.0.0.1:8000",
			header: http.Header{"X-Forwarded-For": {"203.0.113.9, 10.1.2.3"}},
			want:   "203.0.113.9",
		},
		{
			name:   "an address a client put in the chain is passed over for the one the proxy appended",
			remote: "127.0.0.1:8000",
			header: http.Header{"X-Forwarded-For": {"1.2.3.4, 203.0.113.9"}},
			want:   "203.0.113.9",
		},
		{
			name:   "every address trusted: the first of them stands for the client",
			remote: "127.0.0.1:8000",
			header: http.Header{"X-Forwarded-For": {"10.1.1.1, 10.2.2.2"}},
			want:   "10.1.1.1",
		},
		{
			name:   "an X-Real-IP that is no address falls to the chain",
			remote: "127.0.0.1:8000",
			header: http.Header{"X-Real-Ip": {"unknown"}, "X-Forwarded-For": {"198.51.100.5"}},
			want:   "198.51.100.5",
		},
		{
			name:   "a trusted proxy that reports nothing keeps standing for the client",
			remote: "127.0.0.1:8000",
			want:   "127.0.0.1",
		},
		{
			name:   "a header of a client that is not trusted names nothing",
			remote: "203.0.113.7:40000",
			header: http.Header{"X-Real-Ip": {"1.2.3.4"}, "X-Forwarded-For": {"1.2.3.4"}},
			want:   "203.0.113.7",
		},
		{
			name:   "a connection address that is no address stays as it came",
			remote: "not-an-address",
			want:   "not-an-address",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := request(http.MethodGet, "/")
			r.RemoteAddr = tc.remote
			for name, values := range tc.header {
				r.Header[name] = values
			}
			assert.Equal(t, tc.want, clientIP(r, trusted))
		})
	}
}
