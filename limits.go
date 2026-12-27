// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

type limitConn struct {
	net.Conn
	g *genesisNode
}

func (c limitConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if n > 0 {
		c.g.takeBandwidth(n)
		atomic.AddInt64(&c.g.bytesIn, int64(n))
	}
	return n, err
}

func (c limitConn) Write(p []byte) (int, error) {
	c.g.takeBandwidth(len(p))
	n, err := c.Conn.Write(p)
	if n > 0 {
		atomic.AddInt64(&c.g.bytesOut, int64(n))
	}
	return n, err
}

func (g *genesisNode) takeBandwidth(n int) {
	if n <= 0 || g.cfg.Limits.MaxBytesPerSec <= 0 {
		return
	}
	for {
		g.bwMu.Lock()
		now := time.Now()
		if g.bwAt.IsZero() || now.Sub(g.bwAt) >= time.Second {
			g.bwAt = now
			g.bwUsed = 0
		}
		if g.bwUsed+n <= g.cfg.Limits.MaxBytesPerSec {
			g.bwUsed += n
			g.bwMu.Unlock()
			return
		}
		wait := time.Second - now.Sub(g.bwAt)
		g.bwMu.Unlock()
		if wait < time.Millisecond {
			wait = time.Millisecond
		}
		time.Sleep(wait)
	}
}

func (g *genesisNode) beginJob(id string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.jobAt == nil {
		g.jobAt = map[string]time.Time{}
	}
	if len(g.jobAt) >= g.cfg.Limits.MaxJobs {
		return false
	}
	g.jobAt[id] = time.Now()
	g.jobs = len(g.jobAt)
	return true
}

func (g *genesisNode) endJob(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.jobAt != nil {
		delete(g.jobAt, id)
		g.jobs = len(g.jobAt)
	}
}

func (g *genesisNode) expireJobs() {
	g.mu.Lock()
	defer g.mu.Unlock()
	cut := time.Now().Add(-time.Duration(g.cfg.Limits.IdleTimeoutS) * time.Second)
	for id, at := range g.jobAt {
		if at.Before(cut) {
			delete(g.jobAt, id)
		}
	}
	g.jobs = len(g.jobAt)
}

func (g *genesisNode) noteStore(key string) {
	if g.storeAt == nil {
		g.storeAt = map[string]int64{}
	}
	g.storeAt[key] = time.Now().Unix()
}

func (g *genesisNode) retainStore() {
	if g.cfg.Limits.RetentionHours <= 0 {
		return
	}
	cut := time.Now().Add(-time.Duration(g.cfg.Limits.RetentionHours) * time.Hour).Unix()
	g.mu.Lock()
	for key, at := range g.storeAt {
		if at > 0 && at < cut {
			delete(g.store, key)
			delete(g.storeAt, key)
		}
	}
	g.mu.Unlock()
	g.persist()
}

func (g *genesisNode) maintain() {
	for {
		select {
		case <-g.done:
			return
		case <-time.After(time.Minute):
		}
		if g.ln == nil {
			return
		}
		g.expireJobs()
		g.retainStore()
		g.rotateLog()
	}
}

func (g *genesisNode) logPath() string {
	return filepath.Join(g.cfg.Data, "grgpu-infra.log")
}

func (g *genesisNode) rotateLog() {
	path := g.logPath()
	info, err := os.Stat(path)
	if err != nil {
		return
	}
	limit := int64(g.cfg.Limits.LogMaxMB) * 1024 * 1024
	if limit <= 0 || info.Size() < limit {
		return
	}
	keep := g.cfg.Limits.LogKeep
	if keep < 1 {
		keep = 3
	}
	_ = os.Remove(path + "." + logIndex(keep))
	for i := keep - 1; i >= 1; i-- {
		_ = os.Rename(path+"."+logIndex(i), path+"."+logIndex(i+1))
	}
	_ = os.Rename(path, path+".1")
}

func (g *genesisNode) writeLog(line string) {
	g.rotateLog()
	f, err := os.OpenFile(g.logPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	_, _ = f.WriteString(time.Now().UTC().Format(time.RFC3339) + " " + line + "\n")
	_ = f.Close()
}

func logIndex(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

var _ = sync.Mutex{}
