// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package main

import (
	"testing"

	"github.com/libp2p/go-libp2p/core/peer"
	"grgpu/infra"
)

func TestInviteCandidatesPreferExternal(t *testing.T) {
	id, err := peer.Decode("12D3KooWEyoppNCUx8Yx66oV9fJnriXwCcXwDDUA2kj6vnc6iDEp")
	if err != nil {
		t.Fatal(err)
	}
	suffix := "/p2p/" + id.String()
	got := rankInvite([]string{
		"/ip4/127.0.0.1/tcp/4001" + suffix,
		"/ip4/10.0.2.15/tcp/4001" + suffix,
		"/ip4/203.0.113.10/tcp/4001" + suffix,
		"/ip4/203.0.113.10/tcp/4001" + suffix,
		"not-an-address",
	})
	if len(got) != 3 || got[0] != "/ip4/203.0.113.10/tcp/4001"+suffix || got[1] != "/ip4/10.0.2.15/tcp/4001"+suffix || got[2] != "/ip4/127.0.0.1/tcp/4001"+suffix {
		t.Fatalf("%v", got)
	}
}

func TestRelayOrderPrefersInvitationPins(t *testing.T) {
	n := &Node{}
	n.cards = []infra.Card{{Pin: "aaa"}, {Pin: "bbb"}, {Pin: "ccc"}}
	ordered := n.relayOrder([]string{"ccc", "aaa"})
	if len(ordered) != 3 || ordered[0].Pin != "ccc" || ordered[1].Pin != "aaa" || ordered[2].Pin != "bbb" {
		t.Fatalf("%v", ordered)
	}
}
