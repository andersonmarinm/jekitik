package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func privateMode(path string, mode os.FileMode, directory bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(st.Uid) != os.Geteuid() || info.Mode().Perm() != mode || info.IsDir() != directory || (!directory && !info.Mode().IsRegular()) {
		return errors.New("propriedade ou permissões TLS incompatíveis")
	}
	return nil
}

// Publish the whole pair in one rename. A concurrent initializer can reuse the winner.
func managedTLS(data, host string) (string, string, error) {
	if os.Geteuid() == 0 || strings.ContainsAny(host, " /\\\r\n") || host == "" {
		return "", "", errors.New("configure um nome TLS e um usuário dedicado")
	}
	parent, err := os.Lstat(data)
	if err != nil {
		return "", "", err
	}
	st, ok := parent.Sys().(*syscall.Stat_t)
	if !parent.IsDir() || !ok || int(st.Uid) != os.Geteuid() || parent.Mode().Perm()&0022 != 0 {
		return "", "", errors.New("diretório persistente TLS sem proteção de escrita")
	}
	dir := filepath.Join(data, "tls-identity")
	key, cert := filepath.Join(dir, "private.pem"), filepath.Join(dir, "public.pem")
	verify := func() (string, string, error) {
		if err := privateMode(dir, 0700, true); err != nil {
			return "", "", err
		}
		if err := privateMode(key, 0600, false); err != nil {
			return "", "", err
		}
		raw, err := os.ReadFile(cert)
		if err != nil {
			return "", "", err
		}
		block, _ := pem.Decode(raw)
		if block == nil {
			return "", "", errors.New("certificado TLS inválido")
		}
		c, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return "", "", err
		}
		if err = c.VerifyHostname(host); err != nil {
			return "", "", err
		}
		if time.Now().After(c.NotAfter) {
			return "", "", errors.New("certificado TLS expirado")
		}
		return cert, key, nil
	}
	if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
		return verify()
	}
	tmp, err := os.MkdirTemp(data, ".tls-")
	if err != nil {
		return "", "", err
	}
	defer os.RemoveAll(tmp)
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", "", err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return "", "", err
	}
	now := time.Now()
	c := x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "Jekitik"}, NotBefore: now.Add(-5 * time.Minute), NotAfter: now.AddDate(0, 3, 0), BasicConstraintsValid: true, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	if ip := net.ParseIP(host); ip != nil {
		c.IPAddresses = []net.IP{ip}
	} else {
		c.DNSNames = []string{host}
	}
	der, err := x509.CreateCertificate(rand.Reader, &c, &c, &k.PublicKey, k)
	if err != nil {
		return "", "", err
	}
	secret, err := x509.MarshalECPrivateKey(k)
	if err != nil {
		return "", "", err
	}
	if err = os.WriteFile(filepath.Join(tmp, "private.pem"), pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: secret}), 0600); err != nil {
		return "", "", err
	}
	if err = os.WriteFile(filepath.Join(tmp, "public.pem"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0644); err != nil {
		return "", "", err
	}
	if err = os.Rename(tmp, dir); err != nil {
		if _, statErr := os.Lstat(dir); statErr != nil {
			return "", "", err
		}
	}
	return verify()
}

// Metadata only: a successful open establishes readability without reading bytes.
func tlsMetadata(path string) error {
	report := map[string]any{"process_uid": os.Geteuid(), "process_gid": os.Getegid()}
	for name, p := range map[string]string{"key": path, "parent": filepath.Dir(path)} {
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			return errors.New("metadados POSIX indisponíveis")
		}
		report[name] = map[string]any{"uid": st.Uid, "gid": st.Gid, "mode": fmt.Sprintf("%04o", info.Mode().Perm())}
	}
	f, err := os.Open(path)
	report["readable"] = err == nil
	if err == nil {
		f.Close()
	}
	return json.NewEncoder(os.Stdout).Encode(report)
}

func (a *application) certificateStatus(w http.ResponseWriter, r *http.Request) {
	c := a.certificate
	if c == nil {
		respond(w, 200, map[string]bool{"enabled": false})
		return
	}
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Type", "application/x-pem-file")
		w.Header().Set("Content-Disposition", `attachment; filename="jekitik-public.pem"`)
		w.Write(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.Raw}))
		return
	}
	respond(w, 200, map[string]any{"enabled": true, "expires": c.NotAfter, "warning": time.Until(c.NotAfter) <= 30*24*time.Hour})
}
