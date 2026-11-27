package cmd

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha512"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"time"

	"dissert.nucleofusion.com/attcert"
	"dissert.nucleofusion.com/attester/mock"
	"github.com/spf13/cobra"
)

func mockCertCmd() *cobra.Command {
	var certOut, keyOut, amdOut string

	cmd := &cobra.Command{
		Use:   "mockcert",
		Short: "Generate a key and a certificate carrying a mock attestation",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			now := time.Now()

			key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
			if err != nil {
				return err
			}
			pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
			if err != nil {
				return err
			}
			reportData := sha512.Sum512(pubDER)

			m, err := mock.NewMockAttester(now)
			if err != nil {
				return err
			}
			att, err := m.Attest(reportData)
			if err != nil {
				return err
			}
			der, err := attcert.Build(key, att, now)
			if err != nil {
				return err
			}
			keyDER, err := x509.MarshalPKCS8PrivateKey(key)
			if err != nil {
				return err
			}

			if err := writePEM(certOut, 0o644, &pem.Block{Type: "CERTIFICATE", Bytes: der}); err != nil {
				return err
			}
			if err := writePEM(keyOut, 0o600, &pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}); err != nil {
				return err
			}
			// The fake chain is regenerated each run, so save it for verifying later.
			if err := writePEM(amdOut, 0o644,
				&pem.Block{Type: "CERTIFICATE", Bytes: m.Signer.Ark.Raw},
				&pem.Block{Type: "CERTIFICATE", Bytes: m.Signer.Ask.Raw},
				&pem.Block{Type: "CERTIFICATE", Bytes: m.Signer.Vcek.Raw},
			); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "wrote %s, %s, %s (MOCK: not a real attestation)\n", certOut, keyOut, amdOut)
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&certOut, "out", "cert.pem", "certificate output path")
	f.StringVar(&keyOut, "key-out", "key.pem", "private key output path (unencrypted, mock only)")
	f.StringVar(&amdOut, "amd-out", "amd.pem", "fake ARK, ASK and VCEK, needed later to verify")
	return cmd
}
