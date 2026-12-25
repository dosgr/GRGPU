// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package infra

import (
	"bufio"
	"context"
	"encoding/binary"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/huin/goupnp/dcps/internetgateway2"
	natpmp "github.com/jackpal/go-nat-pmp"
)

type mapping struct {
	externalIP   string
	externalPort int
	internalPort int
	kind         string
	stop         chan struct{}
}

func mapPort(port int) *mapping {
	if port < 1 || port > 65535 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if m := mapUPnP(ctx, port); m != nil {
		return m
	}
	return mapNATPMP(port)
}

func lanIPv4() string {
	for _, ip := range localIPv4() {
		if ip.IsPrivate() || virtualBoxNAT(ip) {
			return ip.String()
		}
	}
	if ips := localIPv4(); len(ips) > 0 {
		return ips[0].String()
	}
	return ""
}

type igd interface {
	AddPortMapping(string, uint16, string, uint16, string, bool, string, uint32) error
	DeletePortMapping(string, uint16, string) error
	GetExternalIPAddress() (string, error)
}

func mapUPnP(ctx context.Context, port int) *mapping {
	lan := lanIPv4()
	if lan == "" {
		return nil
	}
	try := func(client igd) *mapping {
		ext, err := client.GetExternalIPAddress()
		if err != nil || net.ParseIP(ext) == nil {
			return nil
		}
		if err = client.AddPortMapping("", uint16(port), "TCP", uint16(port), lan, true, "GRGPU", 3600); err != nil {
			return nil
		}
		m := &mapping{externalIP: ext, externalPort: port, internalPort: port, kind: "upnp", stop: make(chan struct{})}
		go m.renew(func() {
			_ = client.AddPortMapping("", uint16(port), "TCP", uint16(port), lan, true, "GRGPU", 3600)
		}, func() {
			_ = client.DeletePortMapping("", uint16(port), "TCP")
		})
		return m
	}
	if clients, _, err := internetgateway2.NewWANIPConnection2ClientsCtx(ctx); err == nil {
		for _, c := range clients {
			if m := try(c); m != nil {
				return m
			}
		}
	}
	if clients, _, err := internetgateway2.NewWANIPConnection1ClientsCtx(ctx); err == nil {
		for _, c := range clients {
			if m := try(c); m != nil {
				return m
			}
		}
	}
	if clients, _, err := internetgateway2.NewWANPPPConnection1ClientsCtx(ctx); err == nil {
		for _, c := range clients {
			if m := try(c); m != nil {
				return m
			}
		}
	}
	return nil
}

func defaultGateway() net.IP {
	if runtime.GOOS != "linux" {
		return nil
	}
	f, err := os.Open("/proc/net/route")
	if err != nil {
		return nil
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	if !sc.Scan() {
		return nil
	}
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 3 || fields[1] != "00000000" {
			continue
		}
		raw, err := strconv.ParseUint(fields[2], 16, 32)
		if err != nil {
			continue
		}
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], uint32(raw))
		ip := net.IPv4(b[0], b[1], b[2], b[3])
		if ip.IsUnspecified() {
			continue
		}
		return ip
	}
	return nil
}

func mapNATPMP(port int) *mapping {
	gw := defaultGateway()
	if gw == nil {
		return nil
	}
	client := natpmp.NewClientWithTimeout(gw, 2*time.Second)
	ext, err := client.GetExternalAddress()
	if err != nil {
		return nil
	}
	res, err := client.AddPortMapping("tcp", port, port, 3600)
	if err != nil || res == nil || res.MappedExternalPort == 0 {
		return nil
	}
	ip := net.IPv4(ext.ExternalIPAddress[0], ext.ExternalIPAddress[1], ext.ExternalIPAddress[2], ext.ExternalIPAddress[3]).String()
	m := &mapping{externalIP: ip, externalPort: int(res.MappedExternalPort), internalPort: port, kind: "natpmp", stop: make(chan struct{})}
	go m.renew(func() {
		_, _ = client.AddPortMapping("tcp", port, int(res.MappedExternalPort), 3600)
	}, func() {
		_, _ = client.AddPortMapping("tcp", port, int(res.MappedExternalPort), 0)
	})
	return m
}

func (m *mapping) renew(refresh, release func()) {
	tick := time.NewTicker(30 * time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-m.stop:
			release()
			return
		case <-tick.C:
			refresh()
		}
	}
}

func (m *mapping) close() {
	if m == nil || m.stop == nil {
		return
	}
	select {
	case <-m.stop:
	default:
		close(m.stop)
	}
}

// MapPublic asks the local router to forward one TCP port. Call only after explicit consent.
func MapPublic(port int) (externalIP string, externalPort int, release func()) {
	m := mapPort(port)
	if m == nil {
		return "", 0, func() {}
	}
	return m.externalIP, m.externalPort, m.close
}
