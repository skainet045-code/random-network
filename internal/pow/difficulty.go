package pow

import (
	"errors"
	"math"
	"math/big"
	"sort"
	"time"
)

var (
	ErrInvalidDifficultyParams = errors.New("invalid proof-of-work difficulty parameters")
	ErrTimestampTooOld         = errors.New("block timestamp is not greater than median-time-past")
	ErrTimestampTooFarAhead    = errors.New("block timestamp is too far in the future")
)

// DifficultyParams defines a Bitcoin-style periodic retarget profile.
// These values are configuration, not yet approved KRYPTON network constants.
type DifficultyParams struct {
	TargetSpacing    time.Duration
	RetargetInterval uint64
	PowLimit         *big.Int
}

// TargetTimespan is the desired duration of one complete retarget window.
func (p DifficultyParams) TargetTimespan() time.Duration {
	return time.Duration(p.RetargetInterval) * p.TargetSpacing
}

// NextWorkRequired calculates the compact target for a block at nextHeight.
// Between retarget boundaries it preserves previousBits. At a boundary it
// scales the previous target by actualTimespan/targetTimespan, clamps elapsed
// time to [target/4, target*4], and caps the result at PowLimit.
func NextWorkRequired(previousBits uint32, nextHeight uint64, actualTimespan time.Duration, p DifficultyParams) (uint32, error) {
	if p.TargetSpacing <= 0 || p.RetargetInterval == 0 || p.PowLimit == nil ||
		p.PowLimit.Sign() <= 0 || p.PowLimit.BitLen() > 256 ||
		p.RetargetInterval > uint64(math.MaxInt64/int64(p.TargetSpacing)) {
		return 0, ErrInvalidDifficultyParams
	}
	if nextHeight == 0 {
		return 0, ErrInvalidDifficultyParams
	}
	if nextHeight%p.RetargetInterval != 0 {
		if _, err := DecodeCompactTarget(previousBits); err != nil {
			return 0, err
		}
		return previousBits, nil
	}

	oldTarget, err := DecodeCompactTarget(previousBits)
	if err != nil {
		return 0, err
	}
	targetSpan := p.TargetTimespan()
	if targetSpan <= 0 || targetSpan > time.Duration(math.MaxInt64/4) {
		return 0, ErrInvalidDifficultyParams
	}
	actual := actualTimespan
	if actual < targetSpan/4 {
		actual = targetSpan / 4
	}
	if actual > targetSpan*4 {
		actual = targetSpan * 4
	}

	newTarget := new(big.Int).Mul(oldTarget, big.NewInt(int64(actual)))
	newTarget.Div(newTarget, big.NewInt(int64(targetSpan)))
	if newTarget.Sign() <= 0 {
		newTarget.SetInt64(1)
	}
	if newTarget.Cmp(p.PowLimit) > 0 {
		newTarget.Set(p.PowLimit)
	}
	return EncodeCompactTarget(newTarget), nil
}

// EncodeCompactTarget converts a positive <=256-bit target to compact form.
// It emits the canonical unsigned representation used by this reference profile.
func EncodeCompactTarget(target *big.Int) uint32 {
	if target == nil || target.Sign() <= 0 || target.BitLen() > 256 {
		return 0
	}
	size := uint((target.BitLen() + 7) / 8)
	var compact uint32
	if size <= 3 {
		compact = uint32(target.Uint64() << (8 * (3 - size)))
	} else {
		tmp := new(big.Int).Rsh(new(big.Int).Set(target), 8*(size-3))
		compact = uint32(tmp.Uint64())
	}
	if compact&0x00800000 != 0 {
		compact >>= 8
		size++
	}
	return compact | uint32(size<<24)
}

// BlockWork returns floor(2^256/(target+1)), the integer work represented by
// a valid target. The returned integer is newly allocated.
func BlockWork(bits uint32, powLimit *big.Int) (*big.Int, error) {
	target, err := DecodeCompactTarget(bits)
	if err != nil {
		return nil, err
	}
	if powLimit == nil || powLimit.Sign() <= 0 || powLimit.BitLen() > 256 || target.Cmp(powLimit) > 0 {
		return nil, ErrTargetAboveLimit
	}
	numerator := new(big.Int).Lsh(big.NewInt(1), 256)
	denominator := new(big.Int).Add(target, big.NewInt(1))
	return numerator.Div(numerator, denominator), nil
}

// AddChainWork returns the sum of parent cumulative work and this block's work.
func AddChainWork(parentWork *big.Int, bits uint32, powLimit *big.Int) (*big.Int, error) {
	if parentWork == nil || parentWork.Sign() < 0 {
		return nil, ErrInvalidDifficultyParams
	}
	work, err := BlockWork(bits, powLimit)
	if err != nil {
		return nil, err
	}
	return new(big.Int).Add(new(big.Int).Set(parentWork), work), nil
}

// CandidateHasMoreWork is strict: ties keep the current tip, avoiding
// nondeterministic oscillation between equal-work branches.
func CandidateHasMoreWork(candidate, current *big.Int) bool {
	return candidate != nil && candidate.Sign() >= 0 &&
		(current == nil || candidate.Cmp(current) > 0)
}

// MedianTimePast returns the median timestamp from the supplied ancestor
// timestamps. It sorts a copy and does not mutate the caller's slice.
func MedianTimePast(ancestorTimestamps []uint32) (uint32, error) {
	if len(ancestorTimestamps) == 0 {
		return 0, ErrInvalidDifficultyParams
	}
	values := append([]uint32(nil), ancestorTimestamps...)
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	return values[len(values)/2], nil
}

// ValidateTimestamp enforces timestamp > median-time-past and a bounded
// future drift relative to the node's adjusted wall clock.
func ValidateTimestamp(timestamp uint32, ancestorTimestamps []uint32, adjustedNow time.Time, maxFuture time.Duration) error {
	median, err := MedianTimePast(ancestorTimestamps)
	if err != nil {
		return err
	}
	if timestamp <= median {
		return ErrTimestampTooOld
	}
	if maxFuture < 0 {
		return ErrInvalidDifficultyParams
	}
	latest := adjustedNow.Add(maxFuture).Unix()
	if int64(timestamp) > latest {
		return ErrTimestampTooFarAhead
	}
	return nil
}
