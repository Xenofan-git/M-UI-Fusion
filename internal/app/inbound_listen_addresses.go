package app

import (
	"net"
	"net/http"
	"sort"
	"strings"
)

type inboundListenAddress struct {
	Address   string `json:"address"`
	Interface string `json:"interface"`
}

// Only actual local unicast addresses on running interfaces. Loopback and
// wildcard options are presented separately in the UI; tailnet interfaces
// are deliberately omitted. The user can still type any existing address.
func isTailnetListenInterface(name string) bool {
	name = strings.ToLower(name)
	// R5C's independent Tailscale namespace also has an internal host veth.
	return strings.HasPrefix(name, "tailscale") || strings.HasPrefix(name, "tsmts-")
}

func collectInboundListenAddresses(interfaces []net.Interface, addrs func(net.Interface) ([]net.Addr, error)) []inboundListenAddress {
	out := []inboundListenAddress{}
	seen := map[string]bool{}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || isTailnetListenInterface(iface.Name) {
			continue
		}
		items, err := addrs(iface)
		if err != nil {
			continue
		}
		for _, item := range items {
			ip, _, err := net.ParseCIDR(item.String())
			if err != nil {
				ip = net.ParseIP(item.String())
			}
			if ip == nil || !ip.IsGlobalUnicast() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			host := ip.String()
			if seen[host] {
				continue
			}
			seen[host] = true
			out = append(out, inboundListenAddress{Address: host, Interface: iface.Name})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Interface != b.Interface {
			return a.Interface < b.Interface
		}
		av4, bv4 := net.ParseIP(a.Address).To4() != nil, net.ParseIP(b.Address).To4() != nil
		if av4 != bv4 {
			return av4
		}
		return a.Address < b.Address
	})
	return out
}
func (a *App) handleInboundListenAddresses(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Message: "method not allowed"})
		return
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, apiResponse{Message: "local interface addresses unavailable"})
		return
	}
	list := collectInboundListenAddresses(interfaces, func(iface net.Interface) ([]net.Addr, error) { return iface.Addrs() })
	writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: map[string]any{"addresses": list}})
}
