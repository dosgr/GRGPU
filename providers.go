// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
)

// Contacts are dial hints only, never grants. Keep the two ends of a
// successful pairing independent of temporary IP addresses and listeners.
var contactFiles sync.Mutex

func groupContacts(tag string) []string {
	return strings.Fields(read("contacts-" + tag))
}
func storeContact(tag, id string) ([]string, error) {
	contactFiles.Lock()
	defer contactFiles.Unlock()
	ids := []string{id}
	for _, old := range groupContacts(tag) {
		if old != id && len(ids) < 48 {
			ids = append(ids, old)
		}
	}
	return ids, write("contacts-"+tag, []byte(strings.Join(ids, "\n")))
}

func (n *Node) relayTargets() map[peer.ID]bool {
	ids := map[peer.ID]bool{}
	n.Lock()
	defer n.Unlock()
	add := func(id string, hasAddress bool) {
		p, err := peer.Decode(id)
		if err == nil && p != n.h.ID() && !n.acl[id].Block {
			ids[p] = ids[p] || hasAddress
		}
	}
	for addr := range n.known {
		if a, e := address(addr); e == nil {
			add(a.ID.String(), true)
		}
	}
	for _, id := range n.contacts {
		add(id, false)
	}
	for id, r := range n.acl {
		if r.Until == 0 || r.Until > time.Now().Unix() {
			add(id, false)
		}
	}
	return ids
}

func cpuState(p Info) string {
	switch {
	case !p.Authorized:
		return "permission"
	case p.Mode != "on":
		return "inactive"
	case p.Engine != "cpu":
		return "engine"
	case p.Busy:
		return "busy"
	}
	return "ready"
}

// Actively fetch a fresh, requester-specific caps reply. Never turn a
// directory entry, unanswered query or a previous grant into a ready worker.
func (n *Node) providers() map[string]any {
	n.refreshCaps.Lock()
	defer n.refreshCaps.Unlock()
	ctx, cancel := context.WithTimeout(n.ctx, 2500*time.Millisecond)
	defer cancel()
	start := time.Now()
	ids := n.h.Network().Peers()
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for _, p := range ids {
		wg.Go(func() {
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			n.probeContext(ctx, p)
		})
	}
	wg.Wait()
	list := []map[string]any{}
	states := []map[string]any{}
	seen := map[peer.ID]bool{}
	for _, p := range ids {
		seen[p] = true
		n.Lock()
		info, ok := n.infos[p.String()]
		last := n.responded[p]
		n.Unlock()
		state := "unconfirmed"
		if ok && !last.Before(start) && len(n.h.Network().ConnsToPeer(p)) > 0 {
			state = cpuState(info)
		}
		states = append(states, map[string]any{"id": p.String(), "state": state, "route": info.Route, "engine": info.Engine})
		if state == "ready" {
			list = append(list, map[string]any{"id": info.ID, "label": info.ID, "route": info.Route, "engine": info.Engine})
		}
	}
	for p := range n.relayTargets() {
		if !seen[p] {
			states = append(states, map[string]any{"id": p.String(), "state": "reconnecting"})
		}
	}
	return map[string]any{"self": n.h.ID().String(), "providers": list, "peers": states}
}

func (n *Node) confirmTarget(id peer.ID) error {
	ctx, cancel := context.WithTimeout(n.ctx, 12*time.Second)
	defer cancel()
	_, known := n.relayTargets()[id]
	if !known && len(n.h.Network().ConnsToPeer(id)) == 0 {
		return denied
	}
	for ctx.Err() == nil {
		if n.probeContext(ctx, id) {
			for _, p := range n.peers() {
				if p.ID != id.String() {
					continue
				}
				if state := cpuState(p); state != "ready" && state != "busy" {
					return fmt.Errorf("private provider unavailable (%s)", state)
				}
				return nil
			}
		}
		select {
		case <-ctx.Done():
		case <-time.After(180 * time.Millisecond):
		}
	}
	return fmt.Errorf("private peer did not confirm availability before timeout")
}
