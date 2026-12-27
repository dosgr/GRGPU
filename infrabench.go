// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

func runInfraBench() error {
	g, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: os.TempDir() + "/grgpu-bench", Name: "bench"})
	if err != nil {
		return err
	}
	defer g.Close()
	time.Sleep(time.Second)
	idleRSS := rssBytes()
	idleCPU := cpuPercent(time.Second)
	in0, out0 := atomic.LoadInt64(&g.bytesIn), atomic.LoadInt64(&g.bytesOut)
	time.Sleep(time.Second)
	idleIn := atomic.LoadInt64(&g.bytesIn) - in0
	idleOut := atomic.LoadInt64(&g.bytesOut) - out0

	var samples []map[string]any
	for _, n := range []int{1, 4, 8, 16} {
		var conns []interface{ Close() error }
		for i := 0; i < n; i++ {
			c, _, err := meshDial(g.cfg.Listen, nil, "", 2*time.Second)
			if err != nil {
				return err
			}
			conns = append(conns, c)
			msg, _ := json.Marshal(meshMsg{ID: newMsgID(), Op: "ping", TTL: 1, Protocol: protocolVersion})
			_, _ = c.Write(append(msg, '\n'))
		}
		time.Sleep(200 * time.Millisecond)
		samples = append(samples, map[string]any{"connections": n, "rssBytes": rssBytes()})
		for _, c := range conns {
			_ = c.Close()
		}
	}

	relay, err := measureRelay(g)
	if err != nil {
		return err
	}
	report := map[string]any{
		"class":              "measured-local",
		"os":                 runtime.GOOS,
		"arch":               runtime.GOARCH,
		"idleRSSBytes":       idleRSS,
		"idleCPUPercent":     idleCPU,
		"idleBytesInPerSec":  idleIn,
		"idleBytesOutPerSec": idleOut,
		"rssByConnections":   samples,
		"relay":              relay,
		"storeBytes":         dirSize(g.cfg.Data),
		"note":               "RSS, CPU and mesh byte counters measured on this Linux process over loopback. Not an Internet or production capacity result.",
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}

func measureRelay(g *genesisNode) (map[string]any, error) {
	worker, _, err := meshDial(g.cfg.Listen, nil, "", 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer worker.Close()
	hello, _ := json.Marshal(meshMsg{ID: newMsgID(), Op: "hello", TTL: 1, Peer: "bench-worker", Protocol: protocolVersion})
	_, _ = worker.Write(append(hello, '\n'))
	done := make(chan struct{})
	go func() {
		r := bufio.NewReader(worker)
		for {
			line, err := r.ReadBytes('\n')
			if err != nil {
				return
			}
			var msg meshMsg
			if json.Unmarshal(line, &msg) != nil || msg.Op != "forward" {
				continue
			}
			reply, _ := json.Marshal(meshMsg{ID: msg.ID, Op: "result", TTL: 4, From: "bench-worker", To: msg.From, Payload: msg.Payload})
			_, _ = worker.Write(append(reply, '\n'))
		}
	}()
	time.Sleep(200 * time.Millisecond)
	client, _, err := meshDial(g.cfg.Listen, nil, "", 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	hello, _ = json.Marshal(meshMsg{ID: newMsgID(), Op: "hello", TTL: 1, Peer: "bench-client", Protocol: protocolVersion})
	_, _ = client.Write(append(hello, '\n'))
	payload := make([]byte, 32*1024)
	in0, out0 := atomic.LoadInt64(&g.bytesIn), atomic.LoadInt64(&g.bytesOut)
	start := time.Now()
	body, _ := json.Marshal(map[string]string{"blob": string(payload)})
	msg, _ := json.Marshal(meshMsg{ID: newMsgID(), Op: "forward", TTL: 4, From: "bench-client", To: "bench-worker", Payload: body})
	_, _ = client.Write(append(msg, '\n'))
	_ = client.SetReadDeadline(time.Now().Add(5 * time.Second))
	reader := bufio.NewReader(client)
	for {
		line, readErr := reader.ReadBytes('\n')
		if readErr != nil {
			err = readErr
			break
		}
		var reply meshMsg
		if json.Unmarshal(line, &reply) == nil && (reply.Op == "result" || reply.Op == "error") {
			break
		}
	}
	elapsed := time.Since(start)
	close(done)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"payloadBytes": len(payload),
		"bytesIn":      atomic.LoadInt64(&g.bytesIn) - in0,
		"bytesOut":     atomic.LoadInt64(&g.bytesOut) - out0,
		"millis":       elapsed.Milliseconds(),
	}, nil
}

func rssBytes() int64 {
	raw, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return -1
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				kb, _ := strconv.ParseInt(fields[1], 10, 64)
				return kb * 1024
			}
		}
	}
	return -1
}

func cpuPercent(window time.Duration) float64 {
	before := cpuTicks()
	time.Sleep(window)
	after := cpuTicks()
	if before < 0 || after < before {
		return -1
	}
	const ticksPerSecond = 100
	return (float64(after-before) / ticksPerSecond) / window.Seconds() * 100
}

func cpuTicks() int64 {
	raw, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		return -1
	}
	fields := strings.Fields(string(raw))
	if len(fields) < 15 {
		return -1
	}
	utime, _ := strconv.ParseInt(fields[13], 10, 64)
	stime, _ := strconv.ParseInt(fields[14], 10, 64)
	return utime + stime
}

func dirSize(path string) int64 {
	var n int64
	entries, _ := os.ReadDir(path)
	for _, e := range entries {
		info, err := e.Info()
		if err == nil {
			n += info.Size()
		}
	}
	return n
}

func init() {
	if len(os.Args) > 1 && os.Args[1] == "infra-bench" {
		if err := runInfraBench(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
}
