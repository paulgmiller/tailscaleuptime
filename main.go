package main

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"tailscale.com/client/local"
	"tailscale.com/tailcfg"
)

func main() {
	lc := &local.Client{} // uses default tailscaled socket location

	http.HandleFunc("GET /peer/", func(w http.ResponseWriter, r *http.Request) {
		peer := r.URL.Path[len("/peer/"):]
		if peer == "" {
			http.Error(w, "missing peer", http.StatusBadRequest)
			return
		}

		st, err := lc.Status(r.Context())
		if err != nil {
			http.Error(w, "tailscale status failed: "+err.Error(), http.StatusServiceUnavailable)
			return
		}

		// Find peer by hostname (MagicDNS short name or HostName). Adjust matching as you like.
		type out struct {
			Peer           string  `json:"peer"`
			Online         bool    `json:"online"`
			LatencySeconds float64 `json:"latency_seconds,omitempty"`
		}
		resp := out{Peer: peer}

		for _, ps := range st.Peer {
			if !(ps.HostName == peer || ps.DNSName == peer || trimDot(ps.DNSName) == peer) {
				continue
			}
			resp.Online = ps.Online
			pingresp, err := lc.Ping(r.Context(), ps.TailscaleIPs[0], tailcfg.PingPeerAPI)
			if err != nil {
				slog.Error("ping failed", "peer", ps.HostName, "error", err)
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}

			resp.LatencySeconds = pingresp.LatencySeconds
			w.WriteHeader(http.StatusOK)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
			return
		}

		http.Error(w, "peer not found", http.StatusNotFound)
	})

	slog.Info("serving")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		slog.Error("failed to serve", "error", err)
	}
}

func trimDot(s string) string {
	for len(s) > 0 && s[len(s)-1] == '.' {
		s = s[:len(s)-1]
	}
	return s
}
