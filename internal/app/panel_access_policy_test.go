package app

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPanelPublicHTTPRequiresTLS(t *testing.T) {
	tests := []struct {
		peer string
		tls  bool
		want int
	}{
		{"1.1.1.1:1234", false, 403},
		{"[2606:4700::1111]:1234", false, 403},
		{"[::ffff:1.1.1.1]:1234", false, 403},
		{"bad", false, 403},
		{"1.1.1.1:1234", true, 204},
		{"127.0.0.1:1234", false, 204},
		{"[::1]:1234", false, 204},
		{"10.77.0.10:1234", false, 204},
		{"172.31.0.10:1234", false, 204},
		{"192.168.10.1:1234", false, 204},
		{"100.98.198.125:1234", false, 204},
		{"100.128.0.1:1234", false, 403},
		{"[fd7a::abc]:1234", false, 204},
	}
	handler := panelNetworkPolicy(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tt := range tests {
		r := httptest.NewRequest(http.MethodGet, "/login", nil)
		r.RemoteAddr = tt.peer
		r.Header.Set("X-Forwarded-For", "127.0.0.1")
		r.Header.Set("X-Forwarded-Proto", "https")
		if tt.tls {
			r.TLS = &tls.ConnectionState{}
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != tt.want {
			t.Errorf("%s TLS=%v: got %d, want %d", tt.peer, tt.tls, w.Code, tt.want)
		}
	}
}
