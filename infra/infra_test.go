// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Λυκ · GPT
package infra

import (
	"bytes"
	"context"
	"io"
	"net"
	"path/filepath"
	"testing"
	"time"
)

func TestStation(t *testing.T) {
	for _, role := range []string{"relay", "rendezvous", "bundle"} {
		t.Run(role, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "key")
			cfg := Config{Role: role, Listen: "127.0.0.1:0", Limit: 8, Minutes: 1, MiB: 1, KiBs: 1024}
			h, e := Start(cfg, path)
			if e != nil {
				t.Fatal(e)
			}
			defer h.Close()
			card, e := Parse(h.Card())
			if e != nil {
				t.Fatal(e)
			}
			bad := card
			bad.Address = "localhost:1"
			if _, e := Parse(bad.String()); e == nil {
				t.Fatal("modified address accepted")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			slot := token()
			room := token()
			if role != "relay" {
				c, _, e := Open(ctx, card, Request{Op: "list", Room: room, Slot: slot, Value: "opaque"})
				if e != nil {
					t.Fatal(e)
				}
				c.Close()
				c, r, e := Open(ctx, card, Request{Op: "list", Room: room, Slot: token(), Value: "opaque2"})
				if e != nil || len(r.Values) != 1 || r.Values[0] != "opaque" {
					t.Fatal("lookup")
				}
				c.Close()
			}
			if role != "rendezvous" {
				ready := make(chan net.Conn, 1)
				go func() { c, _, _ := Open(ctx, card, Request{Op: "wait", Slot: slot}); ready <- c }()
				for h.State().Waiting == 0 && ctx.Err() == nil {
					time.Sleep(time.Millisecond)
				}
				d, _, e := Open(ctx, card, Request{Op: "dial", Slot: slot})
				if e != nil {
					t.Fatal(e)
				}
				defer d.Close()
				c := <-ready
				if c == nil {
					t.Fatal("reservation")
				}
				defer c.Close()
				c.SetDeadline(time.Now().Add(4 * time.Second))
				start := time.Now()
				go d.Write(bytes.Repeat([]byte{7}, 2<<20))
				n, _ := io.Copy(io.Discard, c)
				if n < 900000 || n > 1<<20 || h.State().Rejected == 0 {
					t.Fatal(n)
				}
				t.Logf("quota enforced, %d bytes in %s, limit 1024 KiB/s", n, time.Since(start))
			}
			h.Close()
			h2, e := Start(cfg, path)
			if e != nil {
				t.Fatal(e)
			}
			defer h2.Close()
			if card.Pin != h2.card.Pin || card.Token == h2.card.Token {
				t.Fatal("restart identity")
			}
			if _, _, e := Open(ctx, card, Request{Op: "ping"}); e == nil {
				t.Fatal("stale session")
			}
		})
	}
}
