package payment

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	transfer "github.com/profause/kupapay/internal/payment/transfer"
)

type instructionRepoStub struct {
	resolved    *ResolvedInstruction
	resolvedErr error

	instructionCalls int
	direction        string
	method           string

	draft      *transfer.TransferModel
	draftErr   error
	draftCalls int
	draftID    string
	draftDir   string
}

func (s *instructionRepoStub) GetInstruction(_ context.Context, direction, method string) (*ResolvedInstruction, error) {
	s.instructionCalls++
	s.direction = direction
	s.method = method
	if s.resolvedErr != nil {
		return nil, s.resolvedErr
	}
	return s.resolved, nil
}

func (s *instructionRepoStub) GetDraftTransfer(_ context.Context, identifier, direction string) (*transfer.TransferModel, error) {
	s.draftCalls++
	s.draftID = identifier
	s.draftDir = direction
	return s.draft, s.draftErr
}

func (s *instructionRepoStub) Create(context.Context, CreatePaymentInstructionRequest) (*CreatePaymentInstructionResponse, error) {
	return nil, nil
}

func (s *instructionRepoStub) Update(context.Context, uuid.UUID, CreatePaymentInstructionRequest) (*CreatePaymentInstructionResponse, error) {
	return nil, nil
}

func resolvedInstruction() *ResolvedInstruction {
	return &ResolvedInstruction{
		Instruction: PaymentInstructionModel{
			UUID:            uuid.New(),
			Direction:       "GHS_XOF",
			MethodID:        uuid.New(),
			Account:         "0303000000",
			AccountName:     "Kupapay Ghana",
			ReferenceFormat: "KP-{id}",
			Provider:        "MTN Ghana",
		},
	}
}

func TestServiceInstructionUsesDraftTransferReconciliationID(t *testing.T) {
	store := &instructionRepoStub{
		resolved: resolvedInstruction(),
		draft:    &transfer.TransferModel{ReconcilisationID: "48290173"},
	}
	svc := &service{store: store}

	got, err := svc.Instruction(context.Background(), PaymentInstructionsRequest{
		Direction:  " ghs_xof ",
		Method:     " MTN ",
		Identifier: " merchant-1 ",
	})
	if err != nil {
		t.Fatalf("Instruction() error = %v", err)
	}
	if store.instructionCalls != 1 || store.direction != "GHS_XOF" || store.method != "MTN" {
		t.Errorf("instruction lookup = %d/%q/%q, want 1/GHS_XOF/MTN", store.instructionCalls, store.direction, store.method)
	}
	if store.draftCalls != 1 || store.draftID != "merchant-1" || store.draftDir != "GHS_XOF" {
		t.Errorf("draft transfer lookup = %d/%q/%q, want 1/merchant-1/GHS_XOF", store.draftCalls, store.draftID, store.draftDir)
	}
	if got.ReferenceFormat != "48290173" {
		t.Errorf("referenceFormat = %q, want the draft transfer reconciliation ID %q", got.ReferenceFormat, "48290173")
	}
	if got.Account != "0303000000" || got.Provider != "MTN Ghana" {
		t.Errorf("response = %+v, want the stored instruction account and provider", got)
	}
}

func TestServiceInstructionKeepsReferenceFormatWithoutDraftTransfer(t *testing.T) {
	store := &instructionRepoStub{resolved: resolvedInstruction()}
	svc := &service{store: store}

	got, err := svc.Instruction(context.Background(), PaymentInstructionsRequest{
		Direction:  "GHS_XOF",
		Method:     "MTN",
		Identifier: "merchant-1",
	})
	if err != nil {
		t.Fatalf("Instruction() error = %v", err)
	}
	if store.draftCalls != 1 {
		t.Errorf("draft transfer lookup calls = %d, want 1", store.draftCalls)
	}
	if got.ReferenceFormat != "KP-{id}" {
		t.Errorf("referenceFormat = %q, want stored %q", got.ReferenceFormat, "KP-{id}")
	}
}

func TestServiceInstructionSkipsTransferLookupWithoutIdentifier(t *testing.T) {
	store := &instructionRepoStub{resolved: resolvedInstruction()}
	svc := &service{store: store}

	got, err := svc.Instruction(context.Background(), PaymentInstructionsRequest{
		Direction:  "GHS_XOF",
		Method:     "MTN",
		Identifier: " ",
	})
	if err != nil {
		t.Fatalf("Instruction() error = %v", err)
	}
	if store.draftCalls != 0 {
		t.Errorf("draft transfer lookup calls = %d, want 0", store.draftCalls)
	}
	if got.ReferenceFormat != "KP-{id}" {
		t.Errorf("referenceFormat = %q, want stored %q", got.ReferenceFormat, "KP-{id}")
	}
}

func TestServiceInstructionPropagatesDraftTransferError(t *testing.T) {
	store := &instructionRepoStub{
		resolved: resolvedInstruction(),
		draftErr: errors.New("boom"),
	}
	svc := &service{store: store}

	_, err := svc.Instruction(context.Background(), PaymentInstructionsRequest{
		Direction:  "GHS_XOF",
		Method:     "MTN",
		Identifier: "merchant-1",
	})
	if err == nil {
		t.Fatal("Instruction() error = nil, want draft transfer lookup error")
	}
}
