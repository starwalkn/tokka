package aastro

import (
	"net/http"
	"strings"
)

var hopByHopHeaders = map[string]struct{}{
	"Connection":          {},
	"Keep-Alive":          {},
	"Proxy-Authenticate":  {},
	"Proxy-Authorization": {},
	"Proxy-Connection":    {},
	"Te":                  {},
	"Trailer":             {},
	"Transfer-Encoding":   {},
	"Upgrade":             {},
}

func connectionOptions(headers http.Header) map[string]struct{} {
	var options map[string]struct{}
	for name, values := range headers {
		if !strings.EqualFold(name, "Connection") {
			continue
		}

		for _, value := range values {
			for token := range strings.SplitSeq(value, ",") {
				option := http.CanonicalHeaderKey(strings.TrimSpace(token))
				if option == "" {
					continue
				}

				if options == nil {
					options = make(map[string]struct{})
				}

				options[option] = struct{}{}
			}
		}
	}

	return options
}

func isHopByHopHeader(name string, options map[string]struct{}) bool {
	name = http.CanonicalHeaderKey(name)
	_, fixed := hopByHopHeaders[name]
	_, nominated := options[name]
	return fixed || nominated
}

func stripHopByHopHeaders(headers http.Header) {
	options := connectionOptions(headers)
	for name := range headers {
		if isHopByHopHeader(name, options) {
			delete(headers, name)
		}
	}
}
