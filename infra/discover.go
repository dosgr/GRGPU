// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package infra

import (
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pion/stun/v3"
)

// Public STUN is used only to learn the mapped IPv4 address. It does not open ports
// and it is not a GRGPU relay, account or coordination service.
var stunServers = []string{"stun.cloudflare.com:3478", "stun.l.google.com:19302"}

var (
	observeMu  sync.Mutex
	observeIP  string
	observeAt  time.Time
	lookupSTUN = stunMappedIPv4
)

func cgnat(ip net.IP) bool {
	v := ip.To4()
	return v != nil && v[0] == 100 && v[1] >= 64 && v[1] <= 127
}

func virtualBoxNAT(ip net.IP) bool {
	v := ip.To4()
	return v != nil && v[0] == 10 && v[1] == 0 && (v[2] == 2 || v[2] == 3)
}

func localIPv4() []net.IP {
	as, _ := net.InterfaceAddrs()
	var out []net.IP
	seen := map[string]bool{}
	for _, a := range as {
		ip, _, err := net.ParseCIDR(a.String())
		if err != nil {
			continue
		}
		v := ip.To4()
		if v == nil || v.IsLoopback() || v.IsLinkLocalUnicast() || v.IsUnspecified() || v.IsMulticast() {
			continue
		}
		s := v.String()
		if seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, v)
	}
	return out
}

func publicIPv4(ip net.IP) bool {
	v := ip.To4()
	return v != nil && v.IsGlobalUnicast() && !v.IsPrivate() && !cgnat(v) && !v.IsLoopback() && !v.IsLinkLocalUnicast()
}

// Assess separates a confirmed observation from an estimate.
// Confirmed means the local interfaces or the STUN mapping directly show the class.
// Estimated means the class is inferred and still needs a second network to verify.
func Assess(locals []net.IP, mapped string, loopbackListen bool) (string, string) {
	class := Classify(locals, mapped, loopbackListen)
	if loopbackListen {
		return class, "confirmed"
	}
	if mapped != "" {
		mip := net.ParseIP(mapped)
		if cgnat(mip) {
			return class, "confirmed"
		}
		for _, ip := range locals {
			if ip.Equal(mip) || cgnat(ip) {
				return class, "confirmed"
			}
		}
		if class == "Behind NAT" || class == "VirtualBox NAT" || class == "CGNAT" {
			return class, "confirmed"
		}
	}
	for _, ip := range locals {
		if cgnat(ip) {
			return class, "confirmed"
		}
	}
	return class, "estimated"
}

// Classify reports the local NAT environment from interface addresses and an optional STUN mapping.
func Classify(locals []net.IP, mapped string, loopbackListen bool) string {
	if loopbackListen {
		return "Loopback"
	}
	vbox, shared, lan, direct := false, false, false, false
	for _, ip := range locals {
		if virtualBoxNAT(ip) {
			vbox = true
		}
		if cgnat(ip) {
			shared = true
		}
		if ip.IsPrivate() {
			lan = true
		}
		if publicIPv4(ip) {
			direct = true
		}
	}
	if mapped != "" {
		mip := net.ParseIP(mapped)
		if cgnat(mip) {
			return "CGNAT"
		}
		for _, ip := range locals {
			if ip.Equal(mip) {
				return "Direct"
			}
		}
	}
	if vbox {
		return "VirtualBox NAT"
	}
	if shared {
		return "CGNAT"
	}
	if direct && mapped == "" {
		return "Direct"
	}
	if lan || mapped != "" {
		return "Behind NAT"
	}
	if direct {
		return "Direct"
	}
	return "Behind NAT"
}

func stunMappedIPv4(servers []string, timeout time.Duration) (string, error) {
	var last error
	for _, server := range servers {
		ip, err := stunOnce(server, timeout)
		if err == nil && ip != "" {
			return ip, nil
		}
		last = err
	}
	if last == nil {
		last = Err
	}
	return "", last
}

func stunOnce(server string, timeout time.Duration) (string, error) {
	conn, err := net.DialTimeout("udp4", server, timeout)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	req := stun.MustBuild(stun.TransactionID, stun.BindingRequest)
	if _, err = conn.Write(req.Raw); err != nil {
		return "", err
	}
	buf := make([]byte, 1500)
	n, err := conn.Read(buf)
	if err != nil {
		return "", err
	}
	res := new(stun.Message)
	res.Raw = append([]byte{}, buf[:n]...)
	if err = res.Decode(); err != nil {
		return "", err
	}
	var mapped stun.XORMappedAddress
	if err = mapped.GetFrom(res); err != nil {
		return "", err
	}
	ip := mapped.IP.To4()
	if ip == nil || ip.IsUnspecified() || ip.IsMulticast() || ip.IsLoopback() {
		return "", Err
	}
	return ip.String(), nil
}

// Observe returns a cached STUN-mapped IPv4 address. Failure leaves the cache empty.
// Do not block a private caps exchange on external STUN or DNS.
func CachedObservation() string {
	if !observeMu.TryLock() {
		return ""
	}
	defer observeMu.Unlock()
	if time.Since(observeAt) > 2*time.Minute {
		return ""
	}
	return observeIP
}

func Observe() string {
	observeMu.Lock()
	defer observeMu.Unlock()
	if time.Since(observeAt) < 2*time.Minute && !observeAt.IsZero() {
		return observeIP
	}
	ip, err := lookupSTUN(stunServers, 1500*time.Millisecond)
	observeAt = time.Now()
	if err != nil {
		observeIP = ""
		return ""
	}
	observeIP = ip
	return ip
}

func validHostPort(addr string) bool {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host == "" || len(host) > 253 || strings.ContainsAny(host, " /\\\t") {
		return false
	}
	n, err := strconv.Atoi(port)
	return err == nil && n >= 1 && n <= 65535
}

func advertiseEndpoint(raw string, port int) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if host, p, err := net.SplitHostPort(raw); err == nil {
		joined := net.JoinHostPort(host, p)
		if !validHostPort(joined) {
			return "", Err
		}
		return joined, nil
	}
	if strings.Contains(raw, ":") || strings.ContainsAny(raw, " /\\\t") || len(raw) > 253 {
		return "", Err
	}
	joined := net.JoinHostPort(raw, strconv.Itoa(port))
	if !validHostPort(joined) {
		return "", Err
	}
	return joined, nil
}

func addCandidate(list []string, addr string) []string {
	if addr == "" || !validHostPort(addr) {
		return list
	}
	for _, have := range list {
		if have == addr {
			return list
		}
	}
	if len(list) >= 8 {
		return list
	}
	return append(list, addr)
}

func rankHostPort(addr string) int {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return 3
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return 0
	}
	if publicIPv4(ip) {
		return 0
	}
	if ip.IsLoopback() {
		return 2
	}
	return 1
}

// PlanCandidates builds the signed fallback chain:
// user Advertise, consented mapping, STUN-mapped IP, local non-loopback, loopback.
func PlanCandidates(advertise string, port int, mappedIP string, mappedPort int, locals []net.IP, loopbackListen bool) (string, []string, error) {
	user, err := advertiseEndpoint(advertise, port)
	if err != nil {
		return "", nil, err
	}
	var list []string
	list = addCandidate(list, user)
	if mappedIP != "" && mappedPort > 0 {
		list = addCandidate(list, net.JoinHostPort(mappedIP, strconv.Itoa(mappedPort)))
	}
	if mappedIP != "" {
		list = addCandidate(list, net.JoinHostPort(mappedIP, strconv.Itoa(port)))
	}
	if !loopbackListen {
		for _, ip := range locals {
			list = addCandidate(list, net.JoinHostPort(ip.String(), strconv.Itoa(port)))
		}
	}
	list = addCandidate(list, net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if len(list) == 0 {
		return "", nil, Err
	}
	primary := list[0]
	if user != "" {
		primary = user
	}
	return primary, list, nil
}
