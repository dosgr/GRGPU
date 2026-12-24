// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Λυκ · GPT · see AUTHORS.md
package infra

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Card struct {
	Address, Pin, Token, Role string
	Expires                   int64
	Signature                 string
}
type Request struct{ Token, Op, Room, Slot, Value string }
type Reply struct {
	OK     bool
	Values []string
}
type Stats struct {
	Paused                          bool
	Online                          bool
	Role                            string
	Port, Active, Waiting, Listings int
	Bytes, Matches, Rejected        int64
	Since                           int64
}
type Config struct {
	Role, Listen, Advertise   string
	Limit, Minutes, MiB, KiBs int
}
type entry struct {
	data  string
	until time.Time
}
type handoff struct {
	conn net.Conn
	done chan struct{}
}
type Hub struct {
	sync.Mutex
	Stats
	cfg     Config
	card    Card
	l       net.Listener
	all     map[net.Conn]bool
	waiting map[string]chan handoff
	records map[string]map[string]entry
}

var Err = errors.New("Infrastructure unavailable or invalid card / Μη διαθέσιμη υποδομή ή άκυρη κάρτα")

func token() string {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func hash(s string) string          { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func Slot(secret, id string) string { return hash("GRGPU2:" + secret + ":" + id) }
func (c Card) bytes() []byte        { c.Signature = ""; b, _ := json.Marshal(c); return b }
func (c Card) String() string {
	b, _ := json.Marshal(c)
	return "grgpu://station/" + base64.RawURLEncoding.EncodeToString(b)
}
func Parse(s string) (Card, error) {
	var c Card
	b, e := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(strings.TrimSpace(s), "grgpu://station/"))
	if e != nil || len(b) > 2048 || json.Unmarshal(b, &c) != nil {
		return c, Err
	}
	pub, _ := hex.DecodeString(c.Pin)
	sig, _ := hex.DecodeString(c.Signature)
	host, p, e := net.SplitHostPort(c.Address)
	port, _ := strconv.Atoi(p)
	if e != nil || host == "" || port < 1 || port > 65535 || len(pub) != 32 || len(c.Token) != 64 || c.Expires <= time.Now().Unix() || !ed25519.Verify(pub, c.bytes(), sig) {
		return c, Err
	}
	return c, nil
}
func Start(cfg Config, path string) (*Hub, error) {
	if cfg.Role != "relay" && cfg.Role != "rendezvous" && cfg.Role != "bundle" {
		return nil, Err
	}
	if cfg.Limit < 2 || cfg.Limit > 128 || cfg.Minutes < 1 || cfg.Minutes > 1440 || cfg.MiB < 1 || cfg.MiB > 65536 || cfg.KiBs < 16 || cfg.KiBs > 1048576 {
		return nil, Err
	}
	seed, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		seed = make([]byte, 32)
		if _, e = rand.Read(seed); e != nil {
			return nil, e
		}
		f, x := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if x != nil {
			return nil, x
		}
		_, e = f.Write(seed)
		f.Close()
	}
	if e != nil || len(seed) != 32 {
		return nil, Err
	}
	priv := ed25519.NewKeyFromSeed(seed)
	pub := priv.Public().(ed25519.PublicKey)
	now := time.Now()
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(now.UnixNano()), NotBefore: now.Add(-time.Hour), NotAfter: now.Add(8 * 24 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature}
	der, e := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, priv)
	if e != nil {
		return nil, e
	}
	l, e := tls.Listen("tcp", cfg.Listen, &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: priv}}})
	if e != nil {
		return nil, e
	}
	port := l.Addr().(*net.TCPAddr).Port
	host := strings.TrimSpace(cfg.Advertise)
	if host == "" {
		host = "127.0.0.1"
		if !l.Addr().(*net.TCPAddr).IP.IsLoopback() {
			as, _ := net.InterfaceAddrs()
			for _, a := range as {
				ip, _, _ := net.ParseCIDR(a.String())
				if ip.To4() != nil && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() {
					host = ip.String()
					break
				}
			}
		}
	}
	card := Card{Address: net.JoinHostPort(host, strconv.Itoa(port)), Pin: hex.EncodeToString(pub), Token: token(), Role: cfg.Role, Expires: now.Add(7 * 24 * time.Hour).Unix()}
	card.Signature = hex.EncodeToString(ed25519.Sign(priv, card.bytes()))
	if _, err := Parse(card.String()); err != nil {
		l.Close()
		return nil, Err
	}
	h := &Hub{Stats: Stats{Online: true, Role: cfg.Role, Port: port, Since: now.Unix()}, l: l, cfg: cfg, card: card, all: map[net.Conn]bool{}, waiting: map[string]chan handoff{}, records: map[string]map[string]entry{}}
	go h.accept()
	return h, nil
}
func (h *Hub) Card() string { return h.card.String() }
func (h *Hub) State() Stats {
	h.Lock()
	defer h.Unlock()
	h.prune()
	s := h.Stats
	s.Active = len(h.all)
	s.Waiting = len(h.waiting)
	return s
}
func (h *Hub) Pause(state bool) {
	h.Lock()
	defer h.Unlock()
	h.Paused = state
	if state {
		h.waiting = map[string]chan handoff{}
		h.records = map[string]map[string]entry{}
		for c := range h.all {
			c.SetDeadline(time.Now())
			c.Close()
		}
	}
}
func (h *Hub) Close() {
	h.Lock()
	defer h.Unlock()
	h.Online = false
	h.l.Close()
	for c := range h.all {
		c.SetDeadline(time.Now())
		c.Close()
	}
}
func (h *Hub) prune() {
	h.Listings = 0
	for room, m := range h.records {
		for id, v := range m {
			if time.Now().After(v.until) {
				delete(m, id)
			} else {
				h.Listings++
			}
		}
		if len(m) == 0 {
			delete(h.records, room)
		}
	}
}
func (h *Hub) accept() {
	count := 0
	next := time.Now().Add(time.Second)
	for {
		c, e := h.l.Accept()
		if e != nil {
			return
		}
		if time.Now().After(next) {
			count = 0
			next = time.Now().Add(time.Second)
		}
		count++
		h.Lock()
		if h.Paused || !h.Online || count > 24 || len(h.all) >= h.cfg.Limit || time.Now().Unix() >= h.card.Expires {
			h.Rejected++
			h.Unlock()
			c.Close()
			continue
		}
		h.all[c] = true
		h.Unlock()
		go h.handle(c)
	}
}
func (h *Hub) handle(c net.Conn) {
	defer func() { c.Close(); h.Lock(); delete(h.all, c); h.Unlock() }()
	c.SetDeadline(time.Now().Add(6 * time.Second))
	var q Request
	if json.NewDecoder(io.LimitReader(c, 8192)).Decode(&q) != nil || subtle.ConstantTimeCompare([]byte(q.Token), []byte(h.card.Token)) != 1 {
		h.Lock()
		h.Rejected++
		h.Unlock()
		return
	}
	send := func(r Reply) bool { return json.NewEncoder(c).Encode(r) == nil }
	if q.Op == "ping" {
		send(Reply{OK: true})
		return
	}
	if len(q.Slot) != 64 {
		return
	}
	if q.Op == "list" && h.cfg.Role != "relay" && len(q.Room) == 64 && len(q.Value) <= 4096 {
		h.Lock()
		h.prune()
		m := h.records[q.Room]
		if m == nil && h.Listings < 256 {
			m = map[string]entry{}
			h.records[q.Room] = m
		}
		var list []string
		if m != nil {
			if _, exists := m[q.Slot]; exists || h.Listings < 256 && len(m) < 48 {
				m[q.Slot] = entry{q.Value, time.Now().Add(35 * time.Second)}
			}
			for k, v := range m {
				if k != q.Slot {
					list = append(list, v.data)
				}
			}
		}
		h.Unlock()
		send(Reply{true, list})
		return
	}
	if h.cfg.Role == "rendezvous" {
		return
	}
	if q.Op == "wait" {
		ch := make(chan handoff)
		h.Lock()
		if h.waiting[q.Slot] != nil || len(h.waiting) >= h.cfg.Limit/2 {
			h.Unlock()
			return
		}
		h.waiting[q.Slot] = ch
		h.Unlock()
		defer func() {
			h.Lock()
			if h.waiting[q.Slot] == ch {
				delete(h.waiting, q.Slot)
			}
			h.Unlock()
		}()
		c.SetDeadline(time.Now().Add(32 * time.Second))
		select {
		case link := <-ch:
			other := link.conn
			defer close(link.done)
			end := time.Now().Add(time.Minute * time.Duration(h.cfg.Minutes))
			c.SetDeadline(end)
			other.SetDeadline(end)
			if !send(Reply{OK: true}) || json.NewEncoder(other).Encode(Reply{OK: true}) != nil {
				other.Close()
				return
			}
			h.Lock()
			h.Matches++
			delete(h.waiting, q.Slot)
			h.Unlock()
			done := make(chan bool, 2)
			pipe := func(a, b net.Conn) {
				buf := make([]byte, 16384)
				defer func() { done <- true }()
				for {
					n, e := a.Read(buf)
					if n > 0 {
						h.Lock()
						if h.Bytes+int64(n) > int64(h.cfg.MiB)<<20 {
							h.Rejected++
							h.Unlock()
							return
						}
						h.Bytes += int64(n)
						h.Unlock()
						if _, x := b.Write(buf[:n]); x != nil {
							return
						}
						time.Sleep(time.Second * time.Duration(n) / time.Duration(h.cfg.KiBs*1024))
					}
					if e != nil {
						return
					}
				}
			}
			go pipe(c, other)
			go pipe(other, c)
			<-done
			other.Close()
		case <-time.After(30 * time.Second):
		}
		return
	}
	if q.Op == "dial" {
		h.Lock()
		ch := h.waiting[q.Slot]
		h.Unlock()
		if ch == nil {
			return
		}
		link := handoff{c, make(chan struct{})}
		select {
		case ch <- link:
			<-link.done
		case <-time.After(500 * time.Millisecond):
		}
	}
}
func Open(ctx context.Context, c Card, q Request) (net.Conn, Reply, error) {
	var r Reply
	if _, e := Parse(c.String()); e != nil {
		return nil, r, Err
	}
	d := tls.Dialer{Config: &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true, VerifyConnection: func(s tls.ConnectionState) error {
		if len(s.PeerCertificates) != 1 {
			return Err
		}
		pub, ok := s.PeerCertificates[0].PublicKey.(ed25519.PublicKey)
		if !ok || hex.EncodeToString(pub) != c.Pin {
			return Err
		}
		return nil
	}}}
	sub, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	conn, e := d.DialContext(sub, "tcp", c.Address)
	if e != nil {
		return nil, r, Err
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	deadline := time.Now().Add(5 * time.Second)
	if q.Op == "wait" {
		deadline = time.Now().Add(34 * time.Second)
	}
	conn.SetDeadline(deadline)
	q.Token = c.Token
	if json.NewEncoder(conn).Encode(q) != nil || json.NewDecoder(io.LimitReader(conn, 240000)).Decode(&r) != nil || !r.OK {
		conn.Close()
		return nil, r, Err
	}
	conn.SetDeadline(time.Time{})
	return conn, r, nil
}
