// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package main

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"github.com/libp2p/go-libp2p/core/peer"
	"grgpu/infra"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed ui/*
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
		exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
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
	}
	rules := map[string]Access{}
	for k, v := range n.acl {
		rules[k] = v
	}
	return map[string]any{"Rules": rules, "Owner": n.owner, "Since": n.began, "Expiry": n.expiry, "Version": version, "Self": me, "Group": n.tag, "Peers": ps, "DHT": n.kad.RoutingTable().Size(), "Hits": n.hits, "PEX": n.pexHits, "Policy": n.cfg, "Reason": n.reason, "Job": job, "Paused": n.paused, "History": append([]Event{}, n.saved.History...), "Plus": n.saved.Plus, "Minus": n.saved.Minus, "UsedWh": float64(n.saved.UsedMS) / 3600000, "Traffic": stats, "Relay": *serveRelay, "LAN": n.mdnsOK}
}
func (n *Node) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; object-src 'none'; base-uri 'none'; img-src 'self' blob: data:")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if "http://"+r.Host+"/" != n.base {
		w.WriteHeader(403)
		return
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
	r.Body = http.MaxBytesReader(w, r.Body, 131072)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	op := strings.TrimPrefix(r.URL.Path, "/api/")
	var e error
	var out any = "ok"
	switch op {
	case "stations":
		var v struct{ Cards string }
		if e = dec.Decode(&v); e == nil {
			e = n.configure(v.Cards, true)
		}
	case "network":
		out = n.networkInfo()
	case "host-start":
		var cfg infra.Config
		if e = dec.Decode(&cfg); e == nil {
			n.guard.Lock()
			if *cpuOnly {
				cfg.Listen = "127.0.0.1:0"
			} else {
				cfg.Listen = ":0"
			}
			if n.local == nil {
				n.local, e = infra.Start(cfg, file("station.key"))
			} else {
				e = infra.Err
			}
			if e == nil {
				out = n.local.Card()
			}
			n.guard.Unlock()
		}
	case "host-stop":
		n.guard.Lock()
		if n.local != nil {
			n.local.Close()
			n.local = nil
		}
		n.guard.Unlock()
	case "status":
		out = n.status()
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
	case "join", "quit", "rotate":
		var v Pair
		if op != "quit" && *groupfile != "" {
			e = denied
		} else if op == "rotate" {
			v.Group = random(32)
		} else if op == "join" {
			var t Ticket
			if e = dec.Decode(&t); e == nil {
				v, e = n.redeem(t)
			}
			if e == nil {
				var seeds []string
				for _, a := range v.Addresses {
					if _, x := address(a); x == nil {
						seeds = append(seeds, a)
					}
				}
				if len(seeds) > 0 {
					e = write("peers-"+groupTag(v.Group), []byte(strings.Join(seeds, ",")))
				}
			}
		}
		if e == nil {
			time.AfterFunc(300*time.Millisecond, func() {
				select {
				case n.quit <- v.Group:
				default:
				}
			})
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
				w.Header().Set("Content-Type", "image/png")
				w.Write(b)
				return
			}
		}
	case "gpu":
		n.Lock()
		n.lastGPU = time.Now()
		if n.pending != nil {
			out = n.pending
		} else {
			out = nil
		}
		n.Unlock()
	case "gpu-result":
		var v struct {
			ID     string
			Pixels []byte
		}
		if e = dec.Decode(&v); e == nil {
			n.Lock()
			if n.pending != nil && n.pending.ID == v.ID {
				select {
				case n.pending.result <- v.Pixels:
					n.pending = nil
				default:
				}
			}
			n.Unlock()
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
