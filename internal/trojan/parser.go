package trojan

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"clash2surge/internal/model"
)

// URIParser parses Trojan URIs into normalized nodes.
type URIParser struct{}

func (URIParser) Parse(line string, lineNo int) (model.Node, error) {
	parsed, err := url.Parse(strings.TrimSpace(line))
	if err != nil {
		return model.Node{}, fmt.Errorf("line %d invalid uri: %w", lineNo, err)
	}

	if parsed.Scheme != "trojan" {
		return model.Node{}, fmt.Errorf("unsupported scheme: %s", parsed.Scheme)
	}

	if parsed.User == nil {
		return model.Node{}, fmt.Errorf("missing password")
	}
	password := parsed.User.Username()
	if password == "" {
		return model.Node{}, fmt.Errorf("missing password")
	}

	server := parsed.Hostname()
	if server == "" {
		return model.Node{}, fmt.Errorf("missing host")
	}

	portStr := parsed.Port()
	if portStr == "" {
		return model.Node{}, fmt.Errorf("missing port")
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 {
		return model.Node{}, fmt.Errorf("invalid port: %s", portStr)
	}

	query := parsed.Query()
	transport := strings.ToLower(query.Get("type"))
	if transport != "" && transport != "tcp" {
		return model.Node{}, fmt.Errorf("unsupported transport type: %s", transport)
	}

	name := server + ":" + portStr
	if parsed.Fragment != "" {
		decodedFragment, decodeErr := url.PathUnescape(parsed.Fragment)
		if decodeErr != nil {
			return model.Node{}, fmt.Errorf("invalid fragment: %w", decodeErr)
		}
		if decodedFragment != "" {
			name = decodedFragment
		}
	}

	sni := query.Get("sni")
	if sni == "" {
		sni = query.Get("peer")
	}

	rawAllowInsecure := strings.ToLower(query.Get("allowInsecure"))
	skipCertVerify := rawAllowInsecure == "1" || rawAllowInsecure == "true"

	return model.Node{
		Name:           name,
		Server:         server,
		Port:           port,
		Password:       password,
		SNI:            sni,
		SkipCertVerify: skipCertVerify,
	}, nil
}
