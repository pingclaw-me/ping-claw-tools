// webhook-listen starts a local HTTP server that prints every incoming
// POST to stdout. Works as a receiver for both PingClaw webhooks and
// OpenClaw gateway hooks — it accepts any POST on any path and
// pretty-prints the JSON body.
//
// Usage:
//
//	go run ./cmd/webhook-listen
//	go run ./cmd/webhook-listen --port 8888
//
// Register a webhook or OpenClaw gateway via curl, pointing at this
// listener (through ngrok or Tailscale Funnel for hosted servers).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

func main() {
	portFlag := flag.String("port", "", "port to listen on (default 19877)")
	flag.Parse()

	port := *portFlag
	if port == "" {
		port = os.Getenv("PORT")
	}
	if port == "" {
		port = "19877"
	}

	var mu sync.Mutex
	var count int

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		ts := time.Now().Format("15:04:05")

		if r.Method != http.MethodPost {
			fmt.Printf("[%s] %s %s (ignored — not a POST)\n", ts, r.Method, r.URL.Path)
			w.WriteHeader(200)
			return
		}

		mu.Lock()
		count++
		idx := count
		mu.Unlock()

		body, _ := io.ReadAll(r.Body)
		r.Body.Close()

		// Auth header
		auth := r.Header.Get("Authorization")
		authDisplay := ""
		if auth != "" {
			tok := strings.TrimPrefix(auth, "Bearer ")
			if len(tok) > 16 {
				tok = tok[:16] + "…"
			}
			authDisplay = tok
		}

		// Pretty-print JSON if possible
		var pretty string
		var parsed any
		if err := json.Unmarshal(body, &parsed); err == nil {
			b, _ := json.MarshalIndent(parsed, "  ", "  ")
			pretty = string(b)
		} else {
			pretty = string(body)
		}

		fmt.Println()
		fmt.Println("─────────────────────────────────────────────")
		fmt.Printf("  #%d  [%s]  %s %s\n", idx, ts, r.Method, r.URL.Path)
		if authDisplay != "" {
			fmt.Printf("  Bearer: %s\n", authDisplay)
		}
		fmt.Println("─────────────────────────────────────────────")
		fmt.Printf("  %s\n", pretty)
		fmt.Println("─────────────────────────────────────────────")
		fmt.Println()

		w.WriteHeader(200)
		fmt.Fprintln(w, "ok")
	})

	fmt.Printf("Listening on :%s — accepts any POST, any path\n\n", port)
	fmt.Printf("Examples:\n")
	fmt.Printf("  Webhook:  curl -X PUT .../pingclaw/webhook -d '{\"url\":\"<TUNNEL>:%s/location\",\"secret\":\"s\"}'\n", port)
	fmt.Printf("  OpenClaw: curl -X POST .../pingclaw/webhook/openclaw -d '{\"gateway_url\":\"<TUNNEL>:%s\",\"hook_token\":\"t\",...}'\n\n", port)
	fmt.Printf("Waiting for POSTs...\n\n")

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
