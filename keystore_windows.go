// SPDX-License-Identifier: AGPL-3.0-only
//go:build windows

package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func sealSecret(plain []byte) ([]byte, error) {
	in := windows.DataBlob{Size: uint32(len(plain))}
	if len(plain) > 0 {
		in.Data = &plain[0]
	}
	var out windows.DataBlob
	if err := windows.CryptProtectData(&in, nil, nil, 0, nil, 0, &out); err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	sealed := make([]byte, out.Size)
	copy(sealed, unsafe.Slice(out.Data, out.Size))
	return append([]byte("dpapi:"), sealed...), nil
}

func openSecret(sealed []byte) ([]byte, error) {
	if len(sealed) >= 6 && string(sealed[:6]) == "plain:" {
		return sealed[6:], nil
	}
	if len(sealed) < 6 || string(sealed[:6]) != "dpapi:" {
		return sealed, nil
	}
	raw := sealed[6:]
	in := windows.DataBlob{Size: uint32(len(raw))}
	if len(raw) > 0 {
		in.Data = &raw[0]
	}
	var out windows.DataBlob
	if err := windows.CryptUnprotectData(&in, nil, nil, 0, nil, 0, &out); err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	plain := make([]byte, out.Size)
	copy(plain, unsafe.Slice(out.Data, out.Size))
	return plain, nil
}
