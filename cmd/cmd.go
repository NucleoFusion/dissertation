package cmd

import (
	"encoding/pem"
	"os"

	"github.com/spf13/cobra"
)

func Execute() error { return newRoot().Execute() }

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:          "attestctl",
		Short:        "Attested node identity tooling (mock mode only for now)",
		SilenceUsage: true,
	}
	root.AddCommand(mockCertCmd(), inspectCmd())
	return root
}

func writePEM(path string, mode os.FileMode, blocks ...*pem.Block) error {
	var out []byte
	for _, b := range blocks {
		out = append(out, pem.EncodeToMemory(b)...)
	}
	return os.WriteFile(path, out, mode)
}
