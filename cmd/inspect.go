package cmd

import (
	"bytes"
	"crypto/sha512"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"time"

	"dissert.nucleofusion.com/attcert"
	"github.com/spf13/cobra"
)

func inspectCmd() *cobra.Command {
	var certPath string
	cmd := &cobra.Command{
		Use:   "inspect",
		Short: "Show the evidence inside a certificate (does NOT verify it)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			data, err := os.ReadFile(certPath)
			if err != nil {
				return err
			}
			block, _ := pem.Decode(data)
			if block == nil {
				return fmt.Errorf("%s: no PEM block found", certPath)
			}
			cert, att, err := attcert.Extract(block.Bytes)
			if err != nil {
				return err
			}
			pubDER, err := x509.MarshalPKIXPublicKey(cert.PublicKey)
			if err != nil {
				return err
			}
			want := sha512.Sum512(pubDER)
			r := att.GetReport()

			w := cmd.OutOrStdout()
			fmt.Fprintln(w, "UNVERIFIED: nothing below is checked against AMD's chain")
			fmt.Fprintf(w, "subject:      %s\n", cert.Subject.CommonName)
			fmt.Fprintf(w, "valid:        %s -> %s\n", cert.NotBefore.Format(time.RFC3339), cert.NotAfter.Format(time.RFC3339))
			fmt.Fprintf(w, "report_data:  %x\n", r.GetReportData())
			fmt.Fprintf(w, "key binding:  %v\n", bytes.Equal(r.GetReportData(), want[:]))
			fmt.Fprintf(w, "measurement:  %x\n", r.GetMeasurement())
			fmt.Fprintf(w, "policy:       %#x\n", r.GetPolicy())
			fmt.Fprintf(w, "cert chain:   %v\n", att.GetCertificateChain() != nil)
			return nil
		},
	}
	cmd.Flags().StringVar(&certPath, "cert", "cert.pem", "certificate to inspect")
	return cmd
}
