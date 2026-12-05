package app

import (
	"net"
	"net/http"
	"net/netip"
)

var sharedVPNRange = netip.MustParsePrefix("100.64.0.0/10")

// Use the socket peer, never incoming proxy headers. LAN, loopback (including
// SSH forwarding), and private or shared-space VPN clients can use HTTP.
// Public peers need TLS before we process credentials or paths.
func panelNetworkPolicy(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil && !privatePanelPeer(r.RemoteAddr) {
			http.Error(w, "HTTPS required for public panel access", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func privatePanelPeer(remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		return false
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	ip = ip.Unmap()
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || sharedVPNRange.Contains(ip)
}
