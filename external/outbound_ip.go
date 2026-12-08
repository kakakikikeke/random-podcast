// Package external provides access to external services.
package external

import (
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strings"
)

const outboundIPv4URL = "https://api.ipify.org"

// FetchOutboundIPv4 retrieves the caller's public IPv4 address.
func FetchOutboundIPv4(client *http.Client) (string, error) {
	resp, err := client.Get(outboundIPv4URL)
	if err != nil {
		return "", fmt.Errorf("request outbound IPv4 address: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("outbound IP service returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 256))
	if err != nil {
		return "", fmt.Errorf("read outbound IPv4 address: %w", err)
	}

	value := strings.TrimSpace(string(body))
	addr, err := netip.ParseAddr(value)
	if err != nil || !addr.Is4() {
		return "", fmt.Errorf("outbound IP service returned invalid IPv4 address: %q", value)
	}

	return addr.String(), nil
}
