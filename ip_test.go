package aastro

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtractClientIP(t *testing.T) {
	trusted := []*net.IPNet{mustParseCIDR("10.0.0.0/8"), mustParseCIDR("fd00::/8")}

	tests := []struct {
		name       string
		remoteAddr string
		headers    http.Header
		want       string
	}{
		{
			name: "Forwarded takes precedence across field lines and selects the nearest untrusted hop",
			headers: http.Header{
				"Forwarded":       {`for=192.0.2.1, FoR="198.51.100.7:4242";proto=https`, `for="[fd00::2]:_port", for=10.0.0.4`},
				"X-Forwarded-For": {"192.0.2.2"},
				"X-Real-Ip":       {"192.0.2.3"},
			},
			want: "198.51.100.7",
		},
		{
			name:    "quoted IPv6 without port and quoted escape and separators in another parameter",
			headers: http.Header{"Forwarded": {`for="[2001:db8::17]";note="a\",b;c", for=10.0.0.4`}},
			want:    "2001:db8::17",
		},
		{
			name:    "IPv6 with port and empty list members",
			headers: http.Header{"Forwarded": {`,for="[2001:db8::17]:4711",;for=10.0.0.4;,`}},
			want:    "2001:db8::17",
		},
		{
			name:    "quoted-pair in the for parameter",
			headers: http.Header{"Forwarded": {`for="192.0.2.\1"`}},
			want:    "192.0.2.1",
		},
		{
			name:    "unknown hop stops the list and falls back to X-Forwarded-For",
			headers: http.Header{"Forwarded": {"for=192.0.2.1,for=unknown,for=10.0.0.4"}, "X-Forwarded-For": {"192.0.2.2, 10.0.0.4"}},
			want:    "192.0.2.2",
		},
		{
			name:    "obfuscated hop stops the list and falls back to X-Real-IP",
			headers: http.Header{"Forwarded": {"for=192.0.2.1,for=_hidden"}, "X-Real-Ip": {"192.0.2.3"}},
			want:    "192.0.2.3",
		},
		{
			name:    "missing for stops the list",
			headers: http.Header{"Forwarded": {"for=192.0.2.1,proto=https"}},
			want:    "10.0.0.5",
		},
		{
			name:    "duplicate for stops the list regardless of parameter case",
			headers: http.Header{"Forwarded": {"for=192.0.2.1;FOR=192.0.2.2"}},
			want:    "10.0.0.5",
		},
		{
			name:    "malformed Forwarded falls back to X-Forwarded-For",
			headers: http.Header{"Forwarded": {`for="[2001:db8::17]`}, "X-Forwarded-For": {"192.0.2.2"}},
			want:    "192.0.2.2",
		},
		{
			name:    "invalid port falls back to the peer",
			headers: http.Header{"Forwarded": {`for="192.0.2.1:bad"`}},
			want:    "10.0.0.5",
		},
		{
			name:    "all Forwarded hops are trusted so there is no client address in that field",
			headers: http.Header{"Forwarded": {`for=10.0.0.4, for="[fd00::2]"`}},
			want:    "10.0.0.5",
		},
		{
			name:    "Connection can nominate Forwarded",
			headers: http.Header{"Forwarded": {"for=192.0.2.1"}, "Connection": {"keep-alive", "fOrWaRdEd"}, "X-Forwarded-For": {"192.0.2.2"}},
			want:    "192.0.2.2",
		},
		{
			name:       "untrusted peer uses its socket address",
			remoteAddr: "[2001:db8::5]:443",
			headers:    http.Header{"Forwarded": {"for=192.0.2.1"}, "X-Forwarded-For": {"192.0.2.2"}, "X-Real-Ip": {"192.0.2.3"}},
			want:       "2001:db8::5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header = tt.headers
			req.RemoteAddr = "10.0.0.5:8080"
			if tt.remoteAddr != "" {
				req.RemoteAddr = tt.remoteAddr
			}

			assert.Equal(t, tt.want, extractClientIP(req, trusted))
		})
	}
}
