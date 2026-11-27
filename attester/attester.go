package attester

import spb "github.com/google/go-sev-guest/proto/sevsnp"

type Attester interface {
	Attest(reportData [64]byte) (*spb.Attestation, error)
}
