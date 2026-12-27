// SPDX-License-Identifier: AGPL-3.0-only
//go:build windows

package main

import (
	"golang.org/x/sys/windows/svc"
)

type infraService struct {
	config string
}

func (s infraService) Execute(args []string, req <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	errCh := make(chan error, 1)
	go func() { errCh <- runInfra([]string{"-config", s.config}) }()
	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for {
		select {
		case c := <-req:
			if c.Cmd == svc.Stop || c.Cmd == svc.Shutdown {
				status <- svc.Status{State: svc.StopPending}
				return false, 0
			}
		case err := <-errCh:
			if err != nil {
				return true, 1
			}
			return false, 0
		}
	}
}

func runWindowsService(config string) error {
	isService, err := svc.IsWindowsService()
	if err != nil || !isService {
		return runInfra([]string{"-config", config})
	}
	return svc.Run("GRGPUInfra", infraService{config: config})
}
