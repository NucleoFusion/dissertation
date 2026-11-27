package mock

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha512"
	"crypto/x509"
	"testing"
	"time"
)

func TestAttestBindsKey(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	reportData := sha512.Sum512(pubDER)

	m, err := NewMockAttester(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	att, err := m.Attest(reportData)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(att.Report.ReportData, reportData[:]) {
		t.Fatal("report_data does not match hash of public key")
	}
	t.Logf("cert chain present: %v", att.CertificateChain != nil)
}
