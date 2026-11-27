package mock

import (
	"time"

	"github.com/google/go-sev-guest/client"
	spb "github.com/google/go-sev-guest/proto/sevsnp"
	sevtest "github.com/google/go-sev-guest/testing"
)

type MockAttester struct {
	Signer *sevtest.AmdSigner // fake ARK/ASK/VCEK; the verifier needs its roots
	Now    time.Time
}

func NewMockAttester(now time.Time) (*MockAttester, error) {
	signer, err := sevtest.DefaultTestOnlyCertChain(sevtest.GetProductName(), now)
	if err != nil {
		return nil, err
	}
	return &MockAttester{Signer: signer, Now: now}, nil
}

func (m *MockAttester) Attest(reportData [64]byte) (*spb.Attestation, error) {
	// The fake only answers inputs it was programmed with, so build it per request.
	tc := sevtest.TestCase{
		Name:   "attest",
		Input:  reportData,
		Output: sevtest.TestRawReport(reportData), // unsigned template
		EK:     sevtest.KeyChoiceVcek,
	}
	qp, err := sevtest.TcQuoteProvider([]sevtest.TestCase{tc},
		&sevtest.DeviceOptions{Signer: m.Signer, Now: m.Now})
	if err != nil {
		return nil, err
	}
	return client.GetQuoteProto(qp, reportData)
}
