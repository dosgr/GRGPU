// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package main

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"github.com/libp2p/go-libp2p/core/peer"
	"grgpu/infra"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed ui
var assets embed.FS
var uiFiles, _ = fs.Sub(assets, "ui")
var static = http.FileServer(http.FS(uiFiles))

func openUI(u string) {
	switch runtime.GOOS {
	case "windows":
		for _, path := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
			for _, exe := range []string{"Microsoft/Edge/Application/msedge.exe", "Google/Chrome/Application/chrome.exe"} {
				p := filepath.Join(os.Getenv(path), exe)
				if filepath.IsAbs(p) && exec.Command(p, "--app="+u).Start() == nil {
					return
				}
			}
		}
		if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start(); err != nil {
			log.Print("dashboard: ", err)
		}
	case "darwin":
		exec.Command("open", u).Start()
	default:
		for _, name := range []string{"google-chrome", "chromium", "chromium-browser"} {
			if exec.Command(name, "--app="+u).Start() == nil {
				return
			}
		}
		exec.Command("xdg-open", u).Start()
	}
}
func (n *Node) status() any {
	me := n.self()
	ps := n.peers()
	n.Lock()
	defer n.Unlock()
	stats := n.bw.GetBandwidthTotals()
	var job Job
	if n.current != nil {
		job = *n.current
		job.Request = nil
	}
	rules := map[string]Access{}
	for k, v := range n.acl {
		rules[k] = v
	}
	return map[string]any{"Revision": n.epoch, "GPUState": n.gpuSnapshot(n.reason), "GPUEvents": append([]gpuEvent{}, n.gpu.events...), "Rules": rules, "Owner": n.owner, "Since": n.began, "Expiry": n.expiry, "Version": version, "Self": me, "Group": n.tag, "Peers": ps, "DHT": n.kad.RoutingTable().Size(), "Hits": n.hits, "PEX": n.pexHits, "Policy": n.cfg, "Reason": n.reason, "Job": job, "Paused": n.paused, "History": append([]Event{}, n.saved.History...), "Plus": n.saved.Plus, "PendingReceipts": len(n.saved.Outbox), "Minus": n.saved.Minus, "UsedWh": float64(n.saved.UsedMS) / 3600000, "Traffic": stats, "Relay": *serveRelay, "LAN": n.mdnsOK}
}
func (n *Node) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; object-src 'none'; base-uri 'none'; img-src 'self' blob: data:")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if "http://"+r.Host+"/" != n.base {
		w.WriteHeader(403)
		return
	}
	if r.URL.Path == "/favicon.ico" {
		r.URL.Path = "/mark.svg"
	}
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		static.ServeHTTP(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != "POST" || subtle.ConstantTimeCompare([]byte(n.token), []byte(r.Header.Get("X-Genesis"))) != 1 || r.Header.Get("Origin") != "" && r.Header.Get("Origin")+"/" != n.base {
		w.WriteHeader(403)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	limit := int64(131072)
	if strings.HasPrefix(r.URL.Path, "/api/job") || strings.HasPrefix(r.URL.Path, "/api/identity") || strings.HasPrefix(r.URL.Path, "/api/alpha6") || strings.HasPrefix(r.URL.Path, "/api/device") || strings.HasPrefix(r.URL.Path, "/api/genesis") || strings.HasPrefix(r.URL.Path, "/api/credit") || strings.HasPrefix(r.URL.Path, "/api/meter") || strings.HasPrefix(r.URL.Path, "/api/developer") || strings.HasPrefix(r.URL.Path, "/api/capabilities") || strings.HasPrefix(r.URL.Path, "/api/infra") || strings.HasPrefix(r.URL.Path, "/api/test-") {
		limit = 8 << 20
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	op := strings.TrimPrefix(r.URL.Path, "/api/")
	var e error
	var out any = "ok"
	transition := op == "meet" || op == "join" || op == "rotate" || op == "quit"
	if transition {
		if (op != "quit" && *groupfile != "") || !n.switching.CompareAndSwap(false, true) {
			http.Error(w, "group locked or transition pending", 409)
			return
		}
		defer func() {
			if e != nil {
				n.switching.Store(false)
			}
		}()
	}
	switch op {
	case "alpha6", "identity-status", "identity-create", "identity-recover", "identity-confirm", "identity-qr", "identity-public-qr", "device-pair", "device-revoke", "genesis-set", "job-submit", "job-status", "job-remote", "credits", "credit-settle", "meter", "help", "contrib", "developer", "capabilities", "infra-status", "infra-advanced", "network-explorer", "presence-settings", "presence-set", "connect-public", "donate-status", "donate-start", "donate-pause", "donate-stop", "support-config", "test-pair-create", "test-pair-accept", "test-pair-list", "test-pair-revoke", "test-stop", "developer-dashboard", "providers", "job-progress":
		out, e = n.alpha6API(op, dec)
	case "stations":
		var v struct {
			Cards   string
			Replace bool
		}
		if e = dec.Decode(&v); e == nil {
			if !v.Replace && strings.TrimSpace(v.Cards) != "" {
				var lines []string
				seen := map[string]bool{}
				for _, c := range n.stations() {
					lines = append(lines, c.String())
					seen[c.Pin] = true
				}
				for _, line := range strings.Fields(v.Cards) {
					card, err := infra.Parse(line)
					if err != nil {
						e = err
						break
					}
					if !seen[card.Pin] {
						lines = append(lines, card.String())
						seen[card.Pin] = true
					}
				}
				if e == nil {
					e = n.configure(strings.Join(lines, "\n"), true)
				}
			} else {
				e = n.configure(v.Cards, true)
			}
		}
	case "network":
		out = n.networkInfo()
		if info, ok := out.(map[string]any); ok {
			info["PublicIP"] = infra.Observe()
		}
	case "map-port":
		var v struct{ Enable bool }
		if e = dec.Decode(&v); e == nil {
			if *cpuOnly && v.Enable {
				e = denied
			} else {
				n.guard.Lock()
				n.mapPort = v.Enable
				n.guard.Unlock()
			}
		}
	case "host-start":
		var cfg infra.Config
		if e = dec.Decode(&cfg); e == nil {
			out, e = n.startHost(cfg)
		}
	case "code":
		var req MeetRequest
		if r.ContentLength != 0 {
			e = dec.Decode(&req)
		}
		if e == nil {
			out, e = n.createCode(req)
		}
	case "host-stop":
		n.guard.Lock()
		if n.local != nil {
			n.local.Close()
			n.local = nil
		}
		n.guard.Unlock()
	case "status":
		// Drain the bounded POST before a large history response on short-lived sockets.
		if _, e = io.Copy(io.Discard, r.Body); e == nil {
			out = n.status()
		}
	case "memory":
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		out = m.HeapAlloc
	case "ping":
		var v Access
		if e = dec.Decode(&v); e == nil {
			e = denied
			for _, p := range n.peers() {
				if p.ID == v.ID {
					id, _ := peer.Decode(v.ID)
					start := time.Now()
					_, e = n.exchange(r.Context(), id, Message{Kind: "caps"})
					out = time.Since(start).Microseconds()
					break
				}
			}
		}
	case "invite":
		var v Access
		if r.ContentLength != 0 {
			e = dec.Decode(&v)
		}
		if e == nil {
			out, e = n.issue(v)
		}
	case "retract":
		n.drop()
	case "grant", "revoke", "block":
		var a Access
		if e = dec.Decode(&a); e == nil {
			e = n.rule(op, a)
		}
	case "meet", "join", "quit", "rotate":
		var v Pair
		ctx, cancel := context.WithTimeout(n.ctx, 28*time.Second)
		defer cancel()
		switch op {
		case "rotate":
			v.Group = random(32)
		case "meet":
			var req MeetRequest
			if e = dec.Decode(&req); e == nil {
				v, e = n.redeemCode(ctx, req)
			}
		case "join":
			var t Ticket
			if e = dec.Decode(&t); e == nil {
				v, e = n.redeem(ctx, t)
			}
		}
		if e == nil && v.Group != "" {
			var seeds []string
			for _, a := range v.Addresses {
				if _, x := address(a); x == nil {
					seeds = append(seeds, a)
				}
			}
			if len(seeds) > 0 {
				e = write("peers-"+groupTag(v.Group), []byte(strings.Join(seeds, ",")))
			}
			if r.Header.Get("X-GRGPU-Dashboard") == "1" {
				out = map[string]string{"next": n.successor}
			}
		}
		if e == nil {
			json.NewEncoder(w).Encode(out)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			time.AfterFunc(250*time.Millisecond, func() {
				select {
				case n.quit <- v.Group:
				case <-n.ctx.Done():
				}
			})
			return
		}
	case "connect":
		var v struct{ Address string }
		if e = dec.Decode(&v); e == nil {
			e = n.connect(v.Address)
		}
	case "start", "pause", "resume", "stop":
		var p Policy
		if op == "start" {
			e = dec.Decode(&p)
		}
		if e == nil {
			e = n.control(op, p)
			if op == "stop" {
				n.drop()
				stopDonation()
			}
		}
	case "pause-job", "resume-job", "cancel":
		n.Lock()
		if n.current != nil {
			n.paused = op == "pause-job"
			if op == "cancel" {
				n.outCancel()
			}
		}
		n.Unlock()
	case "recover":
		var q struct{ ID string }
		var prior Job
		if e = dec.Decode(&q); e == nil {
			if !validID(q.ID) || json.Unmarshal([]byte(read(q.ID+".json")), &prior) != nil || prior.ID != q.ID {
				e = denied
			} else {
				prior.Resume = q.ID
				out, e = n.schedule(prior.Manifest, prior.Plan)
			}
		}
	case "dispatch":
		var task Dispatch
		if e = dec.Decode(&task); e == nil {
			out, e = n.schedule(task.Manifest, task.Plan)
		}
	case "submit":
		var m Manifest
		if e = dec.Decode(&m); e == nil {
			out, e = n.submit(m)
		}
	case "output":
		var v struct{ ID string }
		if e = dec.Decode(&v); e == nil {
			var b []byte
			b, e = n.output(v.ID)
			if e == nil {
				if http.DetectContentType(b) == "image/png" {
					w.Header().Set("Content-Type", "image/png")
				} else {
					w.Header().Set("Content-Type", "application/octet-stream")
				}
				w.Write(b)
				return
			}
		}
	case "gpu", "gpu-open", "gpu-result", "gpu-error":
		var v gpuRequest
		if e = dec.Decode(&v); e == nil {
			out, e = n.gpuAPI(r.Context(), op, v)
		}
	default:
		w.WriteHeader(404)
		return
	}
	if e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	json.NewEncoder(w).Encode(out)
}
