// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	lib "github.com/libp2p/go-libp2p"
	dht "github.com/libp2p/go-libp2p-kad-dht"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/metrics"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/discovery/mdns"
	"github.com/libp2p/go-libp2p/p2p/transport/tcp"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const version = "0.1.0-alpha.6d"

var dir = flag.String("dir", "", "private data directory")
var listen = flag.String("listen", "/ip4/0.0.0.0/tcp/0", "TCP multiaddress")
var web = flag.Int("web", 0, "loopback GUI port, 0=automatic")
var ui = flag.Bool("open", false, "open desktop window")
var headless = flag.Bool("headless", false, "do not open the dashboard")
var devAPI = flag.Bool("developer-api", false, "enable the loopback developer API")
var lan = flag.Bool("mdns", true, "LAN discovery")
var pex = flag.Bool("pex", true, "peer exchange within group")
var seed = flag.String("connect", "", "comma-separated bootstrap addresses")
var relay = flag.String("relay", "", "optional relay peer multiaddress")
var serveRelay = flag.Bool("relay-service", false, "serve as group circuit relay (must be reachable)")
var nat = flag.Bool("map-port", false, "opt in to NAT port mapping")
var groupfile = flag.String("group-file", "", "read 64 hex digits from a private file")
var cpuOnly = flag.Bool("local-only", false, "restrict listener and discovery to loopback")

//go:embed AUTHORS.md
var author string
var about = flag.Bool("about", false, "credits")
var ver = flag.Bool("version", false, "version")

type dashboard struct {
	current atomic.Pointer[Node]
	port    int
}

func (d *dashboard) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if n := d.current.Load(); n != nil {
		n.ServeHTTP(w, r)
		return
	}
	http.Error(w, "switching group", http.StatusServiceUnavailable)
}

type Node struct {
	lastPath    map[peer.ID]string
	responded   map[peer.ID]time.Time
	contacts    []string
	refreshCaps sync.Mutex
	cache       []cachedUnit
	cacheSize   int
	switching   atomic.Bool
	successor   string

	Links
	Gate
	sync.Mutex
	ctx                     context.Context
	h                       host.Host
	kad                     *dht.IpfsDHT
	bw                      *metrics.BandwidthCounter
	group, token, base, tag string
	known                   map[string]bool
	infos                   map[string]Info
	cfg                     Policy
	hw                      Hardware
	mode, reason            string
	active                  int
	cancel                  context.CancelFunc
	epoch                   int
	saved                   Ledger
	current                 *Job
	outCancel               context.CancelFunc
	paused                  bool
	quit                    chan string
	dial                    chan struct{}
	streams                 chan struct{}
	wake                    chan struct{}
	pending                 *Task
	lastGPU                 time.Time
	gpu                     gpuState
	hits, pexHits           int
	mdnsOK                  bool
}
type Ledger struct {
	Day         string
	UsedMS      int64
	Plus, Minus int
	History     []Event
	Accepted    map[string]bool
	Debited     map[string]bool
	Outbox      map[string]settlement
}

func must(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func file(s string) string { return filepath.Join(*dir, s) }
func random(k int) string {
	b := make([]byte, k)
	_, e := rand.Read(b)
	must(e)
	return hex.EncodeToString(b)
}
func write(f string, b []byte) error {
	p := file(f)
	if e := os.WriteFile(p+".new", b, 0600); e != nil {
		return e
	}
	return os.Rename(p+".new", p)
}
func read(f string) string {
	b, e := os.ReadFile(file(f))
	if os.IsNotExist(e) {
		return ""
	}
	must(e)
	return strings.TrimSpace(string(b))
}
func key(s string) []byte {
	b, e := hex.DecodeString(s)
	if e != nil || len(b) != 32 {
		log.Fatal("invalid group key")
	}
	return b
}
func main() {
	flag.Parse()
	if *about || *ver {
		fmt.Println(version, author)
		return
	}
	if *dir == "" {
		conf, e := os.UserConfigDir()
		must(e)
		*dir = filepath.Join(conf, "GRGPU-Genesis")
	}
	must(os.MkdirAll(*dir, 0700))
	if flag.Arg(0) == "help" {
		fmt.Println("GRGPU 0.1.0-alpha.6d\n  grgpu | grgpu -open | START.bat\n  grgpu -headless\n  grgpu infra -config infra.json\n  grgpu testlab run manifest.json\n  grgpu identity create|recover|status\n  grgpu developer init|grant|revoke\n  grgpu [flags] status | open | link | invite | code | join - | meet - | connect MULTIADDR")
		return
	}
	if flag.Arg(0) == "demo" {
		must(demo())
		return
	}
	if flag.Arg(0) == "genesis" || flag.Arg(0) == "infra" {
		must(runInfra(flag.Args()[1:]))
		return
	}
	if flag.Arg(0) == "testlab" {
		must(runTestLab(flag.Args()[1:]))
		return
	}
	if flag.Arg(0) == "test-node" {
		must(runTestNode(flag.Args()[1:]))
		return
	}
	if flag.Arg(0) == "mcp" {
		must(runMCP())
		return
	}
	if flag.Arg(0) == "update" {
		must(updateCLI(flag.Args()[1:]))
		return
	}
	if flag.Arg(0) == "registry" {
		must(registryCLI(flag.Args()[1:]))
		return
	}
	if flag.Arg(0) == "infra-bench" {
		must(runInfraBench())
		return
	}
	if flag.Arg(0) == "identity" {
		must(identityCLI(flag.Args()[1:]))
		return
	}
	if flag.Arg(0) == "developer" {
		must(developerCLI(flag.Args()[1:]))
		return
	}
	if flag.NArg() > 0 {
		cli(flag.Args())
		return
	}
	// Reuse an authenticated running session.
	if raw := read("session"); raw != "" {
		var s Session
		if json.Unmarshal([]byte(raw), &s) == nil && s.Port > 0 {
			if out, e := call(s, "status", nil); e == nil {
				var st struct{ Version string }
				_ = json.Unmarshal([]byte(out), &st)
				if st.Version != "" && st.Version != version {
					log.Fatal("another GRGPU version is running / τρέχει άλλη έκδοση GRGPU: ", st.Version)
				}
				if !*headless && !*cpuOnly {
					openUI(s.url() + "#" + s.Token)
					return
				}
				log.Fatal("node already running")
			}
		}
	}
	id := read("identity")
	if id == "" {
		k, _, e := crypto.GenerateEd25519Key(rand.Reader)
		must(e)
		b, e := crypto.MarshalPrivateKey(k)
		must(e)
		id = hex.EncodeToString(b)
		must(write("identity", []byte(id)))
	}
	b, e := hex.DecodeString(id)
	must(e)
	priv, e := crypto.UnmarshalPrivateKey(b)
	must(e)
	group := read("group")
	if *groupfile != "" {
		b, e := os.ReadFile(*groupfile)
		must(e)
		group = strings.TrimSpace(string(b))
		key(group)
	} else if group == "" {
		group = random(32)
		must(write("group", []byte(group)))
	}
	parent, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	l, e := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *web))
	must(e)
	d := &dashboard{port: l.Addr().(*net.TCPAddr).Port}
	server := &http.Server{Handler: d, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 8 * time.Second, IdleTimeout: 30 * time.Second}
	go server.Serve(l)
	defer server.Close()
	defer os.Remove(file("session"))
	token := random(32)
	first := true
	for {
		next, successor := run(parent, priv, group, d, token, first)
		token = successor
		first = false
		if next == "" {
			break
		}
		group = next
		must(write("group", []byte(group)))
		*seed = ""
		*relay = ""
		*serveRelay = false
	}
}
func run(parent context.Context, priv crypto.PrivKey, group string, d *dashboard, token string, first bool) (string, string) {
	ctx, closeCtx := context.WithCancel(parent)
	defer closeCtx()
	tag := fmt.Sprintf("%x", sha256.Sum256(key(group)))[:12]
	if *cpuOnly {
		*listen = "/ip4/127.0.0.1/tcp/0"
		*lan = false
		*nat = false
	}
	n := &Node{ctx: ctx, group: group, tag: tag, token: token, successor: random(32), bw: metrics.NewBandwidthCounter(), infos: map[string]Info{}, known: map[string]bool{}, mode: "off", quit: make(chan string, 1), dial: make(chan struct{}, 6), streams: make(chan struct{}, 12), wake: make(chan struct{}, 1), cfg: Policy{Duty: 50, Watts: 250, Wh: 100, Engine: "cpu"}}
	n.acl = map[string]Access{}
	n.contacts = groupContacts(tag)
	if raw := read("acl-" + tag); raw != "" {
		must(json.Unmarshal([]byte(raw), &n.acl))
	}
	if raw := read("ledger.json"); raw != "" {
		must(json.Unmarshal([]byte(raw), &n.saved))
	}
	if n.saved.Debited == nil {
		n.saved.Debited = map[string]bool{}
	}
	if n.saved.Outbox == nil {
		n.saved.Outbox = map[string]settlement{}
	}
	if n.saved.Accepted == nil {
		n.saved.Accepted = map[string]bool{}
	}
	n.hw = detect()
	opts := []lib.Option{lib.Identity(priv), lib.PrivateNetwork(key(group)), lib.ListenAddrStrings(*listen), lib.Transport(tcp.NewTCPTransport), lib.BandwidthReporter(n.bw), lib.EnableRelay(), lib.EnableHolePunching(), lib.UserAgent("GRGPU/" + version)}
	if *stationOnly {
		opts = append(opts, lib.ConnectionGater(relayGate{n}))
	}
	if *nat {
		opts = append(opts, lib.NATPortMap())
	}
	if *serveRelay {
		opts = append(opts, lib.ForceReachabilityPublic(), lib.EnableRelayService(), lib.EnableNATService())
	}
	if *relay != "" {
		r, e := address(*relay)
		must(e)
		opts = append(opts, lib.EnableAutoRelayWithStaticRelays([]peer.AddrInfo{*r}), lib.ForceReachabilityPrivate())
	}
	h, e := lib.New(opts...)
	must(e)
	defer h.Close()
	defer n.drop()
	n.h = h
	n.kad, e = dht.New(h, dht.Mode(dht.ModeServer), dht.ProtocolPrefix("/grgpu"), dht.BootstrapPeers(), dht.DisableValues())
	must(e)
	defer n.kad.Close()
	n.kad.Bootstrap(ctx)
	h.SetStreamHandler(protocolName, n.inbound)
	n.loadAlpha6()
	var loops sync.WaitGroup
	loops.Go(n.meshLoop)
	loops.Go(n.bootstrapLoop)
	if first {
		developerAPIOn = *devAPI
		must(startDeveloperAPI())
	}
	if *lan {
		m := mdns.NewMdnsService(h, "_grgpu._udp", n)
		if e := m.Start(); e != nil {
			log.Print("mDNS: ", e)
		} else {
			n.mdnsOK = true
			defer m.Close()
		}
	}
	for _, s := range strings.Split(*seed+","+*relay+","+read("peers-"+tag), ",") {
		if _, e := address(s); e == nil {
			n.known[s] = true
		}
	}
	session := Session{d.port, n.token}
	n.base = session.url()
	d.current.Store(n)
	b, _ := json.Marshal(session)
	must(write("session", b))
	log.Printf("GRGPU %s ready", version)
	defer n.shutdownLinks()
	n.mapPort = *nat
	n.configure(read("stations"), false)
	n.adoptLocalStation()
	go n.discover()
	loops.Go(n.genesisSwarmLoop)
	loops.Go(n.retryReceipts)
	go n.presenceLoop()
	go n.monitor()
	if first && !*headless && !*cpuOnly {
		go openUI(n.base + "#" + n.token)
	}
	var next string
	select {
	case next = <-n.quit:
	case <-ctx.Done():
	}
	n.Lock()
	n.halt("off", "")
	if n.outCancel != nil {
		n.outCancel()
	}
	n.Unlock()
	closeCtx()
	d.current.Store(nil)
	a6.mu.Lock()
	if a6.mesh != nil {
		a6.mesh.Close()
	}
	a6.mu.Unlock()
	loops.Wait()
	h.RemoveStreamHandler(protocolName)
	// Wait for local work to release the ledger before switching group.
	for {
		n.Lock()
		done := n.active == 0 && n.current == nil
		n.Unlock()
		if done {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	return next, n.successor
}

type Session struct {
	Port  int
	Token string
}

func (s Session) url() string { return fmt.Sprintf("http://127.0.0.1:%d/", s.Port) }
func call(s Session, path string, body []byte) (string, error) {
	req, e := http.NewRequest("POST", s.url()+"api/"+path, strings.NewReader(string(body)))
	if e != nil {
		return "", e
	}
	req.Header.Set("X-Genesis", s.Token)
	client := http.Client{Timeout: 40 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, e := client.Do(req)
	if e != nil {
		return "", e
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("%s", out)
	}
	return string(out), nil
}
func cli(a []string) {
	var s Session
	must(json.Unmarshal([]byte(read("session")), &s))
	if a[0] == "link" {
		fmt.Println(s.url() + "#" + s.Token)
		return
	}
	if a[0] == "open" {
		openUI(s.url() + "#" + s.Token)
		return
	}
	var b []byte
	if len(a) > 1 {
		if a[1] == "-" {
			b, _ = io.ReadAll(io.LimitReader(os.Stdin, 131072))
		} else if a[0] == "connect" {
			b, _ = json.Marshal(map[string]string{"Address": a[1]})
		} else {
			b = []byte(a[1])
		}
	}
	out, e := call(s, a[0], b)
	must(e)
	fmt.Print(out)
}
func groupTag(s string) string { return fmt.Sprintf("%x", sha256.Sum256(key(s)))[:12] }
