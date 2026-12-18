package aastro

import (
	"net"
	"net/http"
	"strings"
)

// extractClientIP resolves the real client IP following the chain:
// Forwarded → X-Forwarded-For → X-Real-IP → RemoteAddr.
func extractClientIP(r *http.Request, trustedProxies []*net.IPNet) string {
	peer := remoteIP(r)

	// The peer is the value derived from RemoteAddr.
	// If this peer does not fall within the permitted range
	// of trusted_proxies, we cannot trust its "Forwarded",
	// "X-Forwarded-For", or "X-Real-IP" headers;
	// therefore, we treat the "RemoteAddr" as the client's IP address.
	if peer == nil || !ipInNets(peer, trustedProxies) {
		return peerString(r, peer)
	}

	options := connectionOptions(r.Header)
	if !isHopByHopHeader("Forwarded", options) {
		if ip := forwardedClientIP(r.Header.Values("Forwarded"), trustedProxies); ip != nil {
			return ip.String()
		}
	}

	if xff := r.Header.Get("X-Forwarded-For"); xff != "" && !isHopByHopHeader("X-Forwarded-For", options) {
		parts := strings.Split(xff, ",")

		for i := len(parts) - 1; i >= 0; i-- {
			ip := net.ParseIP(strings.TrimSpace(parts[i]))
			if ip == nil {
				break
			}

			if !ipInNets(ip, trustedProxies) {
				return ip.String()
			}
		}
	}

	if xrip := net.ParseIP(strings.TrimSpace(r.Header.Get("X-Real-IP"))); xrip != nil && !isHopByHopHeader("X-Real-IP", options) {
		return xrip.String()
	}

	return peerString(r, peer)
}

func remoteIP(r *http.Request) net.IP {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}

	return net.ParseIP(host)
}

func peerString(r *http.Request, peer net.IP) string {
	if peer != nil {
		return peer.String()
	}

	return r.RemoteAddr
}

func ipInNets(ip net.IP, nets []*net.IPNet) bool {
	for _, n := range nets {
		if n.Contains(ip) {
			return true
		}
	}

	return false
}
