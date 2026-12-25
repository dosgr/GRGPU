// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package main

import (
	"context"
	"fmt"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/sensors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type Hardware struct {
	CPU, GPU, OS string
	Displays     []string
	Free         uint64
	Threads      int
	RAM, VRAM    uint64
	Temp, Power  float64
}
type Policy struct {
	Engine                string
	Duty, Watts, Wh, Temp int
	Credits               bool
}

func number(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	return v
}
func cmd(name string, args ...string) string {
	c, x := context.WithTimeout(context.Background(), 4*time.Second)
	defer x()
	b, _ := exec.CommandContext(c, name, args...).Output()
	return strings.TrimSpace(string(b))
}
func sense(h *Hardware) {
	h.Temp = 0
	h.Power = 0
	if t, _ := sensors.SensorsTemperatures(); len(t) > 0 {
		for _, v := range t {
			if v.Temperature > h.Temp && v.Temperature < 160 {
				h.Temp = v.Temperature
			}
		}
	}
	s := cmd("nvidia-smi", "--query-gpu=name,memory.total,temperature.gpu,power.draw", "--format=csv,noheader,nounits")
	if s != "" {
		var names []string
		var mb uint64
		for _, line := range strings.Split(s, "\n") {
			a := strings.Split(line, ",")
			if len(a) != 4 {
				continue
			}
			names = append(names, a[0])
			mb += uint64(number(a[1]))
			h.Temp = math.Max(h.Temp, number(a[2]))
			h.Power += number(a[3])
		}
		if len(names) > 0 {
			h.GPU = strings.Join(names, " · ")
			h.VRAM = mb
		}
	}
}
func detect() Hardware {
	h := Hardware{OS: runtime.GOOS + "/" + runtime.GOARCH, Threads: runtime.NumCPU()}
	if list, _ := cpu.Info(); len(list) > 0 {
		h.CPU = list[0].ModelName
	}
	if m, _ := mem.VirtualMemory(); m != nil {
		h.RAM = m.Total >> 20
		h.Free = m.Available >> 20
	}
	switch runtime.GOOS {
	case "windows":
		s := cmd("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false); Get-CimInstance Win32_VideoController | ForEach-Object { Write-Output ($_.Name + '|' + $_.AdapterRAM) }")
		for _, line := range strings.Split(s, "\n") {
			a := strings.Split(line, "|")
			if len(a) == 2 {
				if virtual(a[0]) {
					h.Displays = append(h.Displays, a[0])
					continue
				}
				h.GPU += a[0] + " "
				h.VRAM += uint64(number(a[1])) >> 20
			}
		}
	case "darwin":
		for _, l := range strings.Split(cmd("system_profiler", "SPDisplaysDataType"), "\n") {
			if strings.Contains(l, "Chipset Model:") {
				h.GPU += strings.TrimSpace(strings.SplitN(l, ":", 2)[1]) + " "
			}
			if strings.Contains(l, "VRAM") {
				f := strings.Fields(l)
				if len(f) > 2 {
					m := uint64(number(f[len(f)-2]))
					if f[len(f)-1] == "GB" {
						m *= 1024
					}
					h.VRAM += m
				}
			}
		}
	default:
		for _, l := range strings.Split(cmd("lspci"), "\n") {
			if strings.Contains(l, "VGA") || strings.Contains(l, "3D controller") || strings.Contains(l, "Display controller") {
				h.GPU += l + " "
			}
		}
		paths, _ := filepath.Glob("/sys/class/drm/card[0-9]*/device/mem_info_vram_total")
		for _, p := range paths {
			b, _ := os.ReadFile(p)
			h.VRAM += uint64(number(string(b))) >> 20
		}
	}
	sense(&h)
	return h
}
func (p Policy) valid() bool {
	return (p.Engine == "cpu" || gpuEngine(p.Engine)) && p.Duty >= 10 && p.Duty <= 100 && p.Watts >= 1 && p.Watts <= 3000 && p.Wh >= 1 && p.Wh <= 50000 && p.Temp >= 0 && p.Temp <= 95
}
func (n *Node) day() {
	day := time.Now().UTC().Format("2006-01-02")
	if day > n.saved.Day {
		n.saved.Day = day
		n.saved.UsedMS = 0
	}
}
func (n *Node) risk() string {
	n.day()
	if n.cfg.Temp > 0 && (n.hw.Temp <= 0 || n.hw.Temp >= float64(n.cfg.Temp)) {
		return "thermal"
	}
	if gpuEngine(n.cfg.Engine) && (n.gpu.lease == "" || time.Since(n.lastGPU) > 4*time.Second) {
		return "heartbeat-timeout"
	}
	if n.saved.UsedMS+int64(n.cfg.Watts)*50 > int64(n.cfg.Wh)*3600000 {
		return "energy"
	}
	return ""
}
func (n *Node) halt(mode, reason string) {
	if gpuEngine(n.cfg.Engine) {
		if reason != "" {
			n.gpuLog(reason)
		} else {
			n.gpuLog("stopped")
		}
		n.gpu.lease = ""
		n.gpu.job = "inactive"
	}
	n.mode = mode
	n.reason = reason
	n.epoch++
	n.pending = nil
	if n.cancel != nil {
		n.cancel()
	}
}
func (n *Node) control(action string, p Policy) error {
	n.Lock()
	defer n.Unlock()
	if action == "start" && (gpuEngine(p.Engine) || n.mode != "off") || action == "resume" && gpuEngine(n.cfg.Engine) {
		return denied
	}
	if action == "start" {
		n.epoch++
	}
	return n.controlLocked(action, p)
}
func (n *Node) controlLocked(action string, p Policy) error {
	switch action {
	case "start", "resume":
		if action == "start" {
			if !p.valid() {
				return fmt.Errorf("invalid limits")
			}
			if n.active != 0 {
				return fmt.Errorf("busy")
			}
			n.cfg = p
		} else if n.mode != "paused" {
			return fmt.Errorf("not paused")
		}
		if r := n.risk(); r != "" {
			n.halt("paused", r)
			return fmt.Errorf("%s", r)
		}
		select {
		case n.wake <- struct{}{}:
		default:
		}
		n.mode = "on"
		n.reason = ""
	case "pause":
		if n.mode == "on" {
			n.halt("paused", "manual")
		}
	case "stop":
		n.halt("off", "")
	}
	return nil
}
func (n *Node) monitor() {
	for {
		n.Lock()
		h := n.hw
		running := n.mode == "on"
		n.Unlock()
		pause := 30 * time.Second
		if running {
			pause = 2 * time.Second
		}
		select {
		case <-n.ctx.Done():
			return
		case <-n.wake:
		case <-time.After(pause):
		}
		sense(&h)
		n.Lock()
		n.hw = h
		if n.mode == "on" {
			if r := n.risk(); r != "" {
				n.halt("paused", r)
			}
		}
		n.Unlock()
	}
}

func virtual(name string) bool {
	for _, s := range []string{"virtual", "remote display", "rdp", "basic render", "software", "swiftshader", "indirect display"} {
		if strings.Contains(strings.ToLower(name), s) {
			return true
		}
	}
	return false
}
