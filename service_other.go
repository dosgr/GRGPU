// SPDX-License-Identifier: AGPL-3.0-only
//go:build !windows

package main

func runWindowsService(config string) error {
	return runInfra([]string{"-config", config})
}
