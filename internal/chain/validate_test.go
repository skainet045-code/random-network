package chain

import (
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/skainet045-code/random-network/internal/pow"
)

func testParams() Params {
	limit, _ := pow.DecodeCompactTarget(0x207fffff)
	return Params{
		Difficulty: pow.DifficultyParams{
			TargetSpacing:    10 * time.Minute,
			RetargetInterval: 100,
			PowLimit:         limit,
		},
		MaxFutureDrift: 2 * time.Hour,
	}
}

func validParent() ParentContext {
	var hash [32]byte
	hash[0] = 0x42
	return ParentContext{
		Height:             1,
		Hash:               hash,
		Bits:               0x207fffff,
		Timestamp:          500,
		AncestorTimestamps: []uint32{100, 200, 300, 400, 500},
		CumulativeWork:     big.NewInt(1),
	}
}

func mineEasyHeader(t *testing.T, header pow.Header) pow.Header {
	t.Helper()
	for nonce := uint32(0); ; nonce++ {
		header.Nonce = nonce
		if err := pow.CheckProofOfWork(header.Hash(), header.Bits, testParams().Difficulty.PowLimit); err == nil {
			return header
		}
		if nonce == 100_000 {
			t.Fatal("could not find an easy proof-of-work nonce")
		}
	}
}

func TestValidateHeader(t *testing.T) {
	parent := validParent()
	header := pow.Header{
		Version:   1,
		PrevBlock: parent.Hash,
		Timestamp: 600,
		Bits:      parent.Bits,
	}
	header = mineEasyHeader(t, header)

	validated, err := ValidateHeader(header, parent, testParams(), time.Unix(1_000, 0))
	if err != nil {
		t.Fatal(err)
	}
	if validated.Height != 2 {
		t.Fatalf("height = %d, want 2", validated.Height)
	}
	if validated.Hash != header.Hash() {
		t.Fatal("validated header hash mismatch")
	}
	if validated.CumulativeWork.Cmp(parent.CumulativeWork) <= 0 {
		t.Fatal("cumulative work did not increase")
	}
}

func TestValidateHeaderRejectsWrongParent(t *testing.T) {
	parent := validParent()
	header := pow.Header{Timestamp: 600, Bits: parent.Bits}
	_, err := ValidateHeader(header, parent, testParams(), time.Unix(1_000, 0))
	if !errors.Is(err, ErrWrongParentHash) {
		t.Fatalf("error = %v, want wrong-parent error", err)
	}
}

func TestValidateHeaderRejectsWrongDifficulty(t *testing.T) {
	parent := validParent()
	header := pow.Header{PrevBlock: parent.Hash, Timestamp: 600, Bits: 0x207ffffe}
	_, err := ValidateHeader(header, parent, testParams(), time.Unix(1_000, 0))
	if !errors.Is(err, ErrUnexpectedDifficulty) {
		t.Fatalf("error = %v, want unexpected-difficulty error", err)
	}
}

func TestValidateHeaderRejectsInvalidParentContext(t *testing.T) {
	parent := validParent()
	parent.AncestorTimestamps[len(parent.AncestorTimestamps)-1] = 499
	header := pow.Header{PrevBlock: parent.Hash, Timestamp: 600, Bits: parent.Bits}
	_, err := ValidateHeader(header, parent, testParams(), time.Unix(1_000, 0))
	if !errors.Is(err, ErrInvalidParentContext) {
		t.Fatalf("error = %v, want invalid-parent-context error", err)
	}
}
