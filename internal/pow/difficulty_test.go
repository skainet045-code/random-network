package pow

import (
	"errors"
	"math/big"
	"testing"
	"time"
)

func testDifficultyParams() DifficultyParams {
	limit, _ := DecodeCompactTarget(0x207fffff)
	return DifficultyParams{
		TargetSpacing:    10 * time.Minute,
		RetargetInterval: 10,
		PowLimit:         limit,
	}
}

func TestEncodeDecodeCompactTargetRoundTrip(t *testing.T) {
	for _, bits := range []uint32{0x1d00ffff, 0x207fffff, 0x1b0404cb} {
		target, err := DecodeCompactTarget(bits)
		if err != nil {
			t.Fatal(err)
		}
		if got := EncodeCompactTarget(target); got != bits {
			t.Errorf("round trip %08x -> %08x", bits, got)
		}
	}
}

func TestNextWorkRequiredRetargetAndClamps(t *testing.T) {
	p := testDifficultyParams()
	oldBits := uint32(0x2070ffff)
	oldTarget, err := DecodeCompactTarget(oldBits)
	if err != nil {
		t.Fatal(err)
	}

	got, err := NextWorkRequired(oldBits, 9, time.Minute, p)
	if err != nil || got != oldBits {
		t.Fatalf("non-boundary target = %08x, %v", got, err)
	}

	gotFast, err := NextWorkRequired(oldBits, 10, p.TargetTimespan()/10, p)
	if err != nil {
		t.Fatal(err)
	}
	fastTarget, _ := DecodeCompactTarget(gotFast)
	minimum := new(big.Int).Div(oldTarget, big.NewInt(4))
	if fastTarget.Cmp(minimum) > 0 {
		t.Fatalf("fast retarget target = %x exceeds clamped target %x", fastTarget, minimum)
	}
	if fastTarget.Sign() <= 0 {
		t.Fatal("fast retarget target must remain positive")
	}

	gotSlow, err := NextWorkRequired(oldBits, 20, p.TargetTimespan()*100, p)
	if err != nil {
		t.Fatal(err)
	}
	slowTarget, _ := DecodeCompactTarget(gotSlow)
	if slowTarget.Cmp(p.PowLimit) > 0 {
		t.Fatalf("retarget exceeded pow limit: %x", slowTarget)
	}
}

func TestBlockWorkAndChainwork(t *testing.T) {
	p := testDifficultyParams()
	bits := uint32(0x207fffff)
	work, err := BlockWork(bits, p.PowLimit)
	if err != nil {
		t.Fatal(err)
	}
	if work.Sign() <= 0 {
		t.Fatal("block work must be positive")
	}
	total, err := AddChainWork(big.NewInt(100), bits, p.PowLimit)
	if err != nil {
		t.Fatal(err)
	}
	if total.Cmp(new(big.Int).Add(big.NewInt(100), work)) != 0 {
		t.Fatal("cumulative work was not added correctly")
	}
	if !CandidateHasMoreWork(total, big.NewInt(100)) {
		t.Fatal("higher-work candidate should win")
	}
	if CandidateHasMoreWork(big.NewInt(100), big.NewInt(100)) {
		t.Fatal("equal-work candidate must not replace current tip")
	}
}

func TestMedianTimePastAndTimestampRules(t *testing.T) {
	times := []uint32{300, 100, 200, 500, 400}
	median, err := MedianTimePast(times)
	if err != nil || median != 300 {
		t.Fatalf("median = %d, err = %v", median, err)
	}
	if times[0] != 300 || times[1] != 100 {
		t.Fatal("MedianTimePast mutated input")
	}

	now := time.Unix(1_000, 0)
	if err := ValidateTimestamp(301, times, now, 2*time.Hour); err != nil {
		t.Fatalf("valid timestamp rejected: %v", err)
	}
	if err := ValidateTimestamp(300, times, now, 2*time.Hour); !errors.Is(err, ErrTimestampTooOld) {
		t.Fatalf("expected MTP error, got %v", err)
	}
	if err := ValidateTimestamp(10_000, times, now, 2*time.Hour); !errors.Is(err, ErrTimestampTooFarAhead) {
		t.Fatalf("expected future-time error, got %v", err)
	}
}

func FuzzDecodeCompactTargetNeverPanics(f *testing.F) {
	for _, seed := range []uint32{0, 0x1d00ffff, 0x207fffff, 0x1d80ffff, 0xffffffff} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, bits uint32) {
		target, err := DecodeCompactTarget(bits)
		if err != nil {
			return
		}
		if target.Sign() <= 0 || target.BitLen() > 256 {
			t.Fatalf("decoder returned invalid target for %08x: %x", bits, target)
		}
		encoded := EncodeCompactTarget(target)
		roundTrip, err := DecodeCompactTarget(encoded)
		if err != nil || roundTrip.Sign() <= 0 || roundTrip.BitLen() > 256 {
			t.Fatalf("encoded target is invalid for %08x: bits=%08x err=%v", bits, encoded, err)
		}
	})
}

func TestDifficultyParamsRejectDurationOverflow(t *testing.T) {
	p := testDifficultyParams()
	p.TargetSpacing = time.Duration(1 << 62)
	p.RetargetInterval = 10
	if _, err := NextWorkRequired(0x207fffff, 10, time.Hour, p); !errors.Is(err, ErrInvalidDifficultyParams) {
		t.Fatalf("expected invalid-parameters error, got %v", err)
	}
}
