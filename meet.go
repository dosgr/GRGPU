// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"github.com/libp2p/go-libp2p/core/peer"
	"grgpu/infra"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

const meetAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

type MeetRequest struct {
	ID, Code  string
	Seconds   int64
	Host      bool
	Port      int
	Advertise string
	MapPort   bool
}

func stationCardPaths() []string {
	var paths []string
	if extra := strings.TrimSpace(os.Getenv("GRGPU_STATION_CARD")); extra != "" {
		paths = append(paths, extra)
	}
	if home, err := os.UserConfigDir(); err == nil {
		paths = append(paths, filepath.Join(home, "GRGPU-Station", "station.card"))
	}
	if exe, err := os.Executable(); err == nil {
		paths = append(paths, filepath.Join(filepath.Dir(exe), "station.card"))
	}
	if dir != nil && *dir != "" {
		paths = append(paths, filepath.Join(*dir, "station.card"))
		paths = append(paths, filepath.Join(filepath.Dir(*dir), "GRGPU-Station", "station.card"))
	}
	return paths
}

func (n *Node) adoptLocalStation() {
	for _, path := range stationCardPaths() {
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		card, err := infra.Parse(strings.TrimSpace(string(raw)))
		if err != nil {
			continue
		}
		if *cpuOnly {
			localOnly := true
			for _, addr := range append([]string{card.Address}, card.Candidates...) {
				host, _, splitErr := net.SplitHostPort(addr)
				if splitErr != nil || host != "127.0.0.1" && host != "::1" {
					localOnly = false
					break
				}
			}
			if !localOnly {
				continue
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		conn, _, err := infra.Open(ctx, card, infra.Request{Op: "ping"})
		cancel()
		if err != nil {
			continue
		}
		conn.Close()
		_ = n.adopt([]string{card.String()})
		return
	}
}

func (n *Node) liveRelay() bool {
	for _, station := range n.stations() {
		if station.Role == "rendezvous" {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		conn, _, err := infra.Open(ctx, station, infra.Request{Op: "ping"})
		cancel()
		if err == nil {
			conn.Close()
			return true
		}
	}
	return false
}

func listenFor(port int, localOnly bool) string {
	if port < 0 || port > 65535 {
		port = 0
	}
	host := ""
	if localOnly {
		host = "127.0.0.1"
	}
	if port == 0 {
		if localOnly {
			return "127.0.0.1:0"
		}
		return ":0"
	}
	if host == "" {
		return ":" + itoa(port)
	}
	return host + ":" + itoa(port)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func (n *Node) startHost(cfg infra.Config) (string, error) {
	if cfg.Role == "" {
		cfg.Role = "bundle"
	}
	if cfg.Limit == 0 {
		cfg.Limit = 32
	}
	if cfg.Minutes == 0 {
		cfg.Minutes = 60
	}
	if cfg.MiB == 0 {
		cfg.MiB = 512
	}
	if cfg.KiBs == 0 {
		cfg.KiBs = 2048
	}
	if *cpuOnly {
		cfg.MapPort = false
		if cfg.Listen == "" || cfg.Listen == ":0" || strings.HasPrefix(cfg.Listen, ":") {
			port := 0
			if strings.HasPrefix(cfg.Listen, ":") {
				port = atoi(strings.TrimPrefix(cfg.Listen, ":"))
			}
			cfg.Listen = listenFor(port, true)
		}
	} else if cfg.Listen == "" {
		cfg.Listen = ":0"
	}
	n.guard.Lock()
	busy := n.local != nil
	n.guard.Unlock()
	if busy {
		return "", infra.Err
	}
	hub, err := infra.Start(cfg, file("station.key"))
	if err != nil {
		return "", err
	}
	n.guard.Lock()
	if n.local != nil {
		n.guard.Unlock()
		hub.Close()
		return "", infra.Err
	}
	n.local = hub
	n.guard.Unlock()
	n.rememberHost()
	return hub.Card(), nil
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func (n *Node) ensureInfra(req MeetRequest) (bool, error) {
	// An authenticated automatic relay already serves the invitation.
	// The legacy self-host option must not spawn another listener in this case.
	a6.mu.Lock()
	automatic := a6.mesh != nil && n.h != nil && a6.meshPeer == n.h.ID().String()
	a6.mu.Unlock()
	if automatic {
		return false, nil
	}
	n.adoptLocalStation()
	if n.liveRelay() {
		return false, nil
	}
	if !req.Host || *cpuOnly {
		return false, nil
	}
	_, err := n.startHost(infra.Config{Role: "bundle", Listen: listenFor(req.Port, false), Advertise: req.Advertise, MapPort: req.MapPort && n.mapAllowed()})
	return err == nil, err
}

func shortCode() string {
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		return ""
	}
	out := make([]byte, 8)
	for i, b := range raw {
		out[i] = meetAlphabet[int(b)%len(meetAlphabet)]
	}
	return string(out)
}

func normalizeCode(code string) string {
	code = strings.TrimSpace(code)
	var b strings.Builder
	for _, r := range code {
		if r == '-' || unicode.IsSpace(r) {
			continue
		}
		b.WriteRune(unicode.ToUpper(r))
	}
	return b.String()
}

func shortMeet(code string) bool {
	code = normalizeCode(code)
	if len(code) != 8 {
		return false
	}
	for _, r := range code {
		if !strings.ContainsRune(meetAlphabet, r) {
			return false
		}
	}
	return true
}

func meetKey(short string) []byte {
	sum := sha256.Sum256([]byte("GRGPU4-meet:" + short))
	return sum[:]
}

func sealMeet(short, payload string) (string, error) {
	block, err := aes.NewCipher(meetKey(short))
	if err != nil {
		return "", err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return "", err
	}
	return base64.RawStdEncoding.EncodeToString(aead.Seal(nonce, nonce, []byte(payload), nil)), nil
}

func openMeet(short, value string) (string, error) {
	raw, err := base64.RawStdEncoding.DecodeString(value)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(meetKey(short))
	if err != nil {
		return "", err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil || len(raw) < aead.NonceSize() {
		return "", infra.Err
	}
	plain, err := aead.Open(nil, raw[:aead.NonceSize()], raw[aead.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func (n *Node) publishMeet(ctx context.Context, short, link string) bool {
	value, err := sealMeet(short, link)
	if err != nil || len(value) > 4096 {
		return false
	}
	published := false
	for _, station := range n.stations() {
		if station.Role == "relay" {
			continue
		}
		q := infra.Request{Op: "list", Room: infra.Slot(short, "meet"), Slot: infra.Slot(short, n.h.ID().String()), Value: value}
		conn, _, err := infra.Open(ctx, station, q)
		if err == nil {
			conn.Close()
			published = true
		}
	}
	return published
}

func (n *Node) lookupMeet(parent context.Context, short string) (string, error) {
	n.adoptLocalStation()
	for _, station := range n.stations() {
		if station.Role == "relay" {
			continue
		}
		ctx, cancel := context.WithTimeout(parent, 4*time.Second)
		q := infra.Request{Op: "list", Room: infra.Slot(short, "meet"), Slot: infra.Slot(short, "lookup"), Value: ""}
		conn, reply, err := infra.Open(ctx, station, q)
		cancel()
		if err != nil {
			continue
		}
		conn.Close()
		for _, value := range reply.Values {
			link, openErr := openMeet(short, value)
			if openErr == nil && strings.HasPrefix(link, "grgpu://invite/") {
				return link, nil
			}
		}
	}
	return "", errors.New("CODE · Short code needs the same reachable Station on both computers. Paste the full connection code for a first connection / Ο σύντομος κωδικός θέλει το ίδιο προσβάσιμο Station. Για πρώτη σύνδεση επικόλλησε τον πλήρη κωδικό")
}

func (n *Node) keepMeet(ctx context.Context, short, link string, until int64) {
	for ctx.Err() == nil && time.Now().Unix() < until {
		n.publishMeet(ctx, short, link)
		select {
		case <-ctx.Done():
			return
		case <-time.After(15 * time.Second):
		}
	}
}

func (n *Node) createCode(req MeetRequest) (Ticket, error) {
	if req.Seconds == 0 {
		req.Seconds = 900
	}
	hosted, err := n.ensureInfra(req)
	if err != nil {
		return Ticket{}, err
	}
	ticket, err := n.issue(Access{ID: req.ID, Seconds: req.Seconds})
	if err != nil {
		return Ticket{}, err
	}
	ticket.ID = n.h.ID().String()
	ticket.Code = ticket.Link
	ticket.Hosted = hosted
	short := shortCode()
	ctx, cancel := context.WithTimeout(n.ctx, 4*time.Second)
	published := short != "" && n.publishMeet(ctx, short, ticket.Link)
	cancel()
	if published {
		ticket.Short = short[:4] + "-" + short[4:]
		go n.keepMeet(n.ctx, short, ticket.Link, time.Now().Unix()+req.Seconds)
	}
	return ticket, nil
}

func (n *Node) redeemCode(ctx context.Context, req MeetRequest) (Pair, error) {
	code := strings.TrimSpace(req.Code)
	if code == "" {
		return Pair{}, errors.New("CODE · Enter the connection code / Βάλε τον κωδικό σύνδεσης")
	}
	if req.ID != "" {
		if _, err := peerDecode(req.ID); err != nil {
			return Pair{}, errors.New("ID · Enter the other computer ID / Βάλε το ID του άλλου υπολογιστή")
		}
	}
	link := strings.Join(strings.Fields(code), "")
	if shortMeet(code) {
		found, err := n.lookupMeet(ctx, normalizeCode(code))
		if err != nil {
			return Pair{}, err
		}
		link = found
	}
	if !strings.HasPrefix(link, "grgpu://invite/") && !strings.HasPrefix(link, "grgpu://meet/") {
		return Pair{}, errors.New("FORMAT · Paste the full connection code or the 8-character code / Επικόλλησε τον πλήρη κωδικό ή τον 8ψήφιο κωδικό")
	}
	link = strings.Replace(link, "grgpu://meet/", "grgpu://invite/", 1)
	return n.redeem(ctx, Ticket{Link: link, ID: req.ID})
}

func peerDecode(id string) (string, error) {
	p, err := peer.Decode(id)
	if err != nil || p.String() != id {
		return "", errors.New("id")
	}
	return id, nil
}
