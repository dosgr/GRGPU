// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"fmt"
	"math/big"
	"net"
	"time"
)

func meshCertificate(priv ed25519.PrivateKey) (tls.Certificate, error) {
	pub := priv.Public().(ed25519.PublicKey)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: hex.EncodeToString(pub)},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, priv)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: priv}, nil
}

func meshPublicID(raw [][]byte) (string, error) {
	if len(raw) == 0 {
		return "", fmt.Errorf("missing mesh certificate")
	}
	cert, err := x509.ParseCertificate(raw[0])
	if err != nil {
		return "", err
	}
	pub, ok := cert.PublicKey.(ed25519.PublicKey)
	if !ok {
		return "", fmt.Errorf("mesh certificate is not Ed25519")
	}
	return hex.EncodeToString(pub), nil
}

func meshServerConfig(cert tls.Certificate) *tls.Config {
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequestClientCert,
		NextProtos:   []string{"grgpu-mesh/0.6"},
	}
}

func meshClientConfig(cert *tls.Certificate, pin string) *tls.Config {
	cfg := &tls.Config{
		MinVersion:         tls.VersionTLS13,
		InsecureSkipVerify: true,
		NextProtos:         []string{"grgpu-mesh/0.6"},
		VerifyPeerCertificate: func(raw [][]byte, _ [][]*x509.Certificate) error {
			id, err := meshPublicID(raw)
			if err != nil {
				return err
			}
			if pin != "" && pin != id {
				return fmt.Errorf("genesis pin mismatch")
			}
			return nil
		},
	}
	if cert != nil {
		cfg.Certificates = []tls.Certificate{*cert}
	}
	return cfg
}

func meshListen(addr string, cert tls.Certificate) (net.Listener, error) {
	return tls.Listen("tcp", addr, meshServerConfig(cert))
}

func meshDial(addr string, cert *tls.Certificate, pin string, timeout time.Duration) (net.Conn, string, error) {
	d := &net.Dialer{Timeout: timeout}
	c, err := tls.DialWithDialer(d, "tcp", addr, meshClientConfig(cert, pin))
	if err != nil {
		return nil, "", err
	}
	id, err := meshPublicID([][]byte{c.ConnectionState().PeerCertificates[0].Raw})
	if err != nil {
		c.Close()
		return nil, "", err
	}
	return c, id, nil
}
