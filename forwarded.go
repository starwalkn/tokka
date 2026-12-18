package aastro

import (
	"net"
	"strings"
)

// RFC 7239 §§5.2 and 7.1 order the for chain from the client toward the gateway.
func forwardedClientIP(values []string, trustedProxies []*net.IPNet) net.IP {
	for i := len(values) - 1; i >= 0; i-- {
		elements, ok := splitForwarded(values[i], ',')
		if !ok {
			return nil
		}

		for j := len(elements) - 1; j >= 0; j-- {
			if elements[j] == "" {
				continue
			}

			ip := forwardedElementIP(elements[j])
			if ip == nil || !ipInNets(ip, trustedProxies) {
				return ip
			}
		}
	}

	return nil
}

// RFC 7239 §4 allows commas and semicolons inside a quoted parameter value.
func splitForwarded(value string, separator byte) ([]string, bool) {
	var parts []string

	start := 0
	quoted := false

	for i := 0; i < len(value); i++ {
		switch {
		case value[i] == '\\' && quoted:
			i++
		case value[i] == '"':
			quoted = !quoted
		case value[i] == separator && !quoted:
			parts = append(parts, strings.Trim(value[start:i], " \t"))
			start = i + 1
		}
	}

	if quoted {
		return nil, false
	}

	return append(parts, strings.Trim(value[start:], " \t")), true
}

func forwardedElementIP(element string) net.IP {
	pairs, ok := splitForwarded(element, ';')
	if !ok {
		return nil
	}

	seen := make(map[string]struct{}, len(pairs))

	var ip net.IP

	for _, pair := range pairs {
		if pair == "" {
			continue
		}

		name, raw, found := strings.Cut(pair, "=")
		if !found || !isHTTPToken(name) {
			return nil
		}

		name = strings.ToLower(name)
		if _, duplicate := seen[name]; duplicate {
			return nil
		}
		seen[name] = struct{}{}

		value, valid := forwardedValue(raw)
		if !valid {
			return nil
		}

		if name == "for" {
			ip = forwardedNodeIP(value)
		}
	}

	return ip
}

func forwardedValue(raw string) (string, bool) {
	if !strings.HasPrefix(raw, `"`) {
		return raw, isHTTPToken(raw)
	}

	if len(raw) < 2 || !strings.HasSuffix(raw, `"`) {
		return "", false
	}

	value := raw[1 : len(raw)-1]

	var decoded strings.Builder

	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '"':
			return "", false
		case '\\':
			i++
			if i == len(value) {
				return "", false
			}
		}
		decoded.WriteByte(value[i])
	}

	return decoded.String(), true
}

func isHTTPToken(s string) bool {
	const tchar = "!#$%&'*+-.^_\x60|~0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz" // RFC 9110 §5.6.2.

	return s != "" && strings.IndexFunc(s, func(r rune) bool {
		return !strings.ContainsRune(tchar, r)
	}) < 0
}

// RFC 7239 §6 writes IPv6 in brackets and allows a numeric or obfuscated port.
func forwardedNodeIP(node string) net.IP {
	if strings.HasPrefix(node, "[") {
		host, rest, found := strings.Cut(node[1:], "]")
		if !found || !strings.Contains(host, ":") {
			return nil
		}
		if rest != "" {
			port, present := strings.CutPrefix(rest, ":")
			if !present || !validForwardedPort(port) {
				return nil
			}
		}

		return net.ParseIP(host)
	}

	host, port, hasPort := strings.Cut(node, ":")
	if hasPort && !validForwardedPort(port) {
		return nil
	}

	return net.ParseIP(host)
}

func validForwardedPort(port string) bool {
	if token, obfuscated := strings.CutPrefix(port, "_"); obfuscated {
		const obfuscatedChars = "._-0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

		return token != "" && strings.IndexFunc(token, func(r rune) bool {
			return !strings.ContainsRune(obfuscatedChars, r)
		}) < 0
	}

	const maxPortDigits = 5

	return len(port) > 0 && len(port) <= maxPortDigits && strings.IndexFunc(port, func(r rune) bool {
		return r < '0' || r > '9'
	}) < 0
}
