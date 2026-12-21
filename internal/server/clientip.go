// SPDX-License-Identifier: MIT

package server

import (
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

// clientIP returns the address a request comes from. It is the address of the connection,
// unless it is one of the trusted proxies: then it is the address the proxy reports the
// client at — in X-Real-IP, or in X-Forwarded-For, read from its end past every address a
// trusted proxy stands for. A header a client that is not trusted sends names nothing.
func clientIP(r *http.Request, trusted []netip.Prefix) string {
	remote, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	address := remote.Addr().Unmap()
	if !standsFor(trusted, address) {
		return address.String()
	}
	if reported, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("X-Real-IP"))); err == nil {
		return reported.Unmap().String()
	}

	// The proxies append to the chain: the client stands before the trusted ones, and when
	// every address is trusted, the first of them stands for the client.
	client := address
	lines := r.Header.Values("X-Forwarded-For")
	for i := len(lines) - 1; i >= 0; i-- {
		hops := strings.Split(lines[i], ",")
		for j := len(hops) - 1; j >= 0; j-- {
			hop, err := netip.ParseAddr(strings.TrimSpace(hops[j]))
			if err != nil {
				continue
			}
			hop = hop.Unmap()
			if !standsFor(trusted, hop) {
				return hop.String()
			}
			client = hop
		}
	}
	return client.String()
}

// standsFor says whether the networks hold an address.
func standsFor(networks []netip.Prefix, address netip.Addr) bool {
	return slices.ContainsFunc(networks, func(network netip.Prefix) bool { return network.Contains(address) })
}
