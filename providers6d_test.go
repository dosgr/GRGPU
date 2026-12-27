// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestPrivateCPUAvailability(t *testing.T) {
	for label, info := range map[string]Info{
		"ready":      {Engine: "cpu", Mode: "on", Authorized: true},
		"permission": {Engine: "cpu", Mode: "on"},
		"inactive":   {Engine: "cpu", Mode: "paused", Authorized: true},
		"busy":       {Engine: "cpu", Mode: "on", Authorized: true, Busy: true},
		"engine":     {Engine: "webgpu", Mode: "on", Authorized: true},
	} {
		if cpuState(info) != label {
			t.Fatal(label, info)
		}
	}
}
func TestContactScope(t *testing.T) {
	orig := *dir
	*dir = t.TempDir()
	defer func() { *dir = orig }()
	for i := 0; i < 50; i++ {
		if _, e := storeContact("red", fmt.Sprint(i)); e != nil {
			t.Fatal(e)
		}
	}
	ids, e := storeContact("red", "5")
	if e != nil || len(ids) != 48 || !slices.Equal(ids, groupContacts("red")) || ids[0] != "5" || slices.Contains(ids[1:], "5") || len(groupContacts("green")) != 0 {
		t.Fatal(e, ids)
	}
}
