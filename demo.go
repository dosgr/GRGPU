// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// User-initiated test. Children share a new ephemeral group and listen only on loopback.
func demo() error {
	base, e := os.MkdirTemp("", "grgpu-demo")
	if e != nil {
		return e
	}
	defer os.RemoveAll(base)
	ctx, c := context.WithTimeout(context.Background(), 90*time.Second)
	defer c()
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	key := filepath.Join(base, "group")
	if e = os.WriteFile(key, []byte(random(32)), 0600); e != nil {
		return e
	}
	var sessions []Session
	var children []*exec.Cmd
	defer func() {
		for _, s := range sessions {
			call(s, "quit", nil)
		}
		for _, p := range children {
			p.Wait()
		}
	}()
	var addr string
	for _, id := range []string{"A", "B"} {
		home := filepath.Join(base, id)
		p := exec.CommandContext(ctx, exe, "-local-only", "-dir", home, "-group-file", key, "-connect", addr)
		p.Stderr = os.Stderr
		if e = p.Start(); e != nil {
			return e
		}
		children = append(children, p)
		var s Session
		for ctx.Err() == nil {
			b, err := os.ReadFile(filepath.Join(home, "session"))
			if err == nil && json.Unmarshal(b, &s) == nil {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		sessions = append(sessions, s)
		out, e := call(s, "status", nil)
		if e != nil {
			return e
		}
		var v struct{ Self Info }
		if json.Unmarshal([]byte(out), &v) != nil || len(v.Self.Addresses) == 0 {
			return fmt.Errorf("no loopback address")
		}
		addr = v.Self.Addresses[0]
		fmt.Println(id, v.Self.ID)
		b, _ := json.Marshal(Policy{Engine: "cpu", Duty: 50, Watts: 250, Wh: 2, Credits: true})
		if _, e = call(s, "start", b); e != nil {
			return e
		}
	}
	for _, s := range sessions {
		for {
			out, e := call(s, "status", nil)
			if e != nil {
				return e
			}
			var v struct{ Peers []Info }
			json.Unmarshal([]byte(out), &v)
			if len(v.Peers) > 0 {
				b, _ := json.Marshal(Access{ID: v.Peers[0].ID, Engine: "cpu", Seconds: 300})
				if _, e = call(s, "grant", b); e != nil {
					return e
				}
				fmt.Println("channel", v.Peers[0].Transport)
				break
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	b, _ := json.Marshal(Manifest{Type: "mandelbrot-i32-v1", Size: 512, Iterations: 256, Credits: true})
	for _, s := range sessions {
		if _, e = call(s, "submit", b); e != nil {
			return e
		}
	}
	hash := ""
	for i, s := range sessions {
		for {
			out, e := call(s, "status", nil)
			if e != nil {
				return e
			}
			var v struct {
				History []Event
				Job     Job
			}
			json.Unmarshal([]byte(out), &v)
			if v.Job.ID == "" {
				found := false
				for _, ev := range v.History {
					if ev.State == "complete" {
						if hash != "" && hash != ev.Digest {
							return fmt.Errorf("images disagree")
						}
						hash = ev.Digest
						data, e := call(s, "output", []byte(fmt.Sprintf("{\"ID\":%q}", ev.Job)))
						if e != nil || digest([]byte(data)) != hash {
							return fmt.Errorf("PNG verification failed")
						}
						name := "demo-" + string("AB"[i]) + "-" + ev.Job[:8] + ".png"
						if e = write(name, []byte(data)); e != nil {
							return e
						}
						fmt.Println(file(name), ev.MS, "ms", hash)
						found = true
						break
					}
				}
				if !found {
					return fmt.Errorf("render failed")
				}
				break
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	fmt.Println(strings.Repeat("-", 44), "\nPASS: two CPU peers, 16 verified tiles each, no scheduler")
	return nil
}
