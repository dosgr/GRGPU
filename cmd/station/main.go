// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Λυκ · GPT · see AUTHORS.md
package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"grgpu/infra"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var page string

func main() {
	role := flag.String("role", "", "relay | rendezvous | bundle (explicit start / άμεση έναρξη)")
	addr := flag.String("listen", ":0", "listen / ακρόαση")
	host := flag.String("advertise", "", "reachable host / προσβάσιμος κόμβος")
	mapPort := flag.Bool("map-port", false, "opt in to UPnP or NAT-PMP / προαιρετική χαρτογράφηση")
	home, _ := os.UserConfigDir()
	dir := flag.String("dir", filepath.Join(home, "GRGPU-Station"), "private folder / ιδιωτικός φάκελος")
	limit := flag.Int("limit", 32, "connections / συνδέσεις")
	quota := flag.Int("mib", 512, "MiB per run / ανά εκκίνηση")
	rate := flag.Int("kib", 2048, "KiB/s per direction per pair / ανά κατεύθυνση και ζεύγος")
	duration := flag.Int("minutes", 60, "minutes per session / λεπτά σύνδεσης")
	flag.Parse()
	if os.MkdirAll(*dir, 0700) != nil {
		panic(infra.Err)
	}
	var hub *infra.Hub
	var mu sync.Mutex
	start := func(cfg infra.Config) error {
		var e error
		hub, e = infra.Start(cfg, filepath.Join(*dir, "station.key"))
		if e != nil {
			return e
		}
		if os.WriteFile(filepath.Join(*dir, "station.card"), []byte(hub.Card()), 0600) != nil {
			hub.Close()
			hub = nil
			return infra.Err
		}
		fmt.Println("Listening / Ακρόαση TCP", hub.State().Port, "· private station.card / ιδιωτικό αρχείο")
		return nil
	}
	if *role != "" {
		if start(infra.Config{Role: *role, Listen: *addr, Advertise: *host, MapPort: *mapPort, Limit: *limit, Minutes: *duration, MiB: *quota, KiBs: *rate}) != nil {
			panic(infra.Err)
		}
		select {}
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	base := "http://" + l.Addr().String()
	b := make([]byte, 32)
	rand.Read(b)
	secret := hex.EncodeToString(b)
	url := base + "/#" + secret
	fmt.Println("Local control only · Μην κοινοποιήσεις", url)
	srv := http.Server{ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 6 * time.Second, IdleTimeout: 30 * time.Second}
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
		if r.Host != l.Addr().String() {
			w.WriteHeader(403)
			return
		}
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, page)
			return
		}
		if r.Method != "POST" || r.Header.Get("Origin") != base || r.Header.Get("X-Station") != secret {
			w.WriteHeader(403)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/start":
			var cfg infra.Config
			if hub != nil || json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&cfg) != nil {
				http.Error(w, "Station already running or settings invalid / Το Station ήδη τρέχει ή οι ρυθμίσεις είναι άκυρες", 400)
				return
			}
			if strings.HasPrefix(*addr, "127.0.0.1:") {
				cfg.Listen = *addr
			}
			if err := start(cfg); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
		case "/pause", "/resume":
			if hub != nil {
				hub.Pause(r.URL.Path == "/pause")
			}
		case "/stop", "/quit":
			if hub != nil {
				hub.Close()
				hub = nil
				os.Remove(filepath.Join(*dir, "station.card"))
			}
			if r.URL.Path == "/quit" {
				time.AfterFunc(300*time.Millisecond, func() { srv.Close() })
			}
		}
		if hub == nil {
			json.NewEncoder(w).Encode(map[string]any{"PublicIP": infra.Observe()})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"State": hub.State(), "Card": hub.Card(), "PublicIP": hub.State().Mapped})
	})
	switch runtime.GOOS {
	case "windows":
		cmd := filepath.Join(os.Getenv("SystemRoot"), "System32", "rundll32.exe")
		if filepath.IsAbs(cmd) {
			exec.Command(cmd, "url.dll,FileProtocolHandler", url).Start()
		}
	case "darwin":
		exec.Command("open", url).Start()
	default:
		if strings.TrimSpace(os.Getenv("DISPLAY")+os.Getenv("WAYLAND_DISPLAY")) != "" {
			exec.Command("xdg-open", url).Start()
		}
	}
	srv.Serve(l)
}
