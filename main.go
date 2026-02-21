package main

import (
	"encoding/json"
	"net/http"
	"time"

	"tailscale.com/client/local"
)

func main() {
	lc := &local.Client{} // uses default tailscaled socket location

	http.HandleFunc("/peer/", func(w http.ResponseWriter, r *http.Request) {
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
			Peer     string    `json:"peer"`
			Online   bool      `json:"online"`
			LastSeen time.Time `json:"last_seen,omitempty"`
			OK       bool      `json:"ok"`
		}
		resp := out{Peer: peer}

		for _, ps := range st.Peer {
			if ps.HostName == peer || ps.DNSName == peer || trimDot(ps.DNSName) == peer {
				resp.Online = ps.Online
				if ps.LastSeen != nil {
					resp.LastSeen = *ps.LastSeen
				}
				// Simple policy: OK if Online OR last seen within 5 minutes
				ok := ps.Online
				if !ok && ps.LastSeen != nil && time.Since(*ps.LastSeen) < 5*time.Minute {
					ok = true
				}
				resp.OK = ok

				if !ok {
					w.WriteHeader(http.StatusServiceUnavailable)
				} else {
					w.WriteHeader(http.StatusOK)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(resp)
				return
			}
		}

		http.Error(w, "peer not found", http.StatusNotFound)
	})

	_ = http.ListenAndServe("127.0.0.1:8080", nil)
}

func trimDot(s string) string {
	for len(s) > 0 && s[len(s)-1] == '.' {
		s = s[:len(s)-1]
	}
	return s
}
