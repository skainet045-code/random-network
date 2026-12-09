// Package chain contains the first integration layer for validating a
// candidate KRYPTON header against an already validated parent context.
package chain

import (
	"errors"
	"math"
	"math/big"
	"time"

	"github.com/skainet045-code/random-network/internal/pow"
)

var (
	ErrInvalidParentContext = errors.New("invalid parent context")
	ErrWrongParentHash      = errors.New("header does not reference the selected parent")
	ErrUnexpectedDifficulty = errors.New("header difficulty does not match expected difficulty")
)

// ParentContext must be assembled from authenticated, previously validated
// chain state. AncestorTimestamps are ordered oldest to newest and must end
// with Timestamp. At retarget boundaries RetargetWindowStartTimestamp is the
// timestamp at the start of the completed retarget window.
type ParentContext struct {
	Height                       uint64
	Hash                         [32]byte
	Bits                         uint32
	Timestamp                    uint32
	AncestorTimestamps           []uint32
	RetargetWindowStartTimestamp uint32
	CumulativeWork               *big.Int
}

// Params contains network-specific validation settings. These are provisional
// until KRYPTON's complete consensus profile is formally adopted.
type Params struct {
	Difficulty     pow.DifficultyParams
	MaxFutureDrift time.Duration
}

// ValidatedHeader is the result of validating a header against its parent.
// CumulativeWork is an independent big.Int and may be safely retained.
type ValidatedHeader struct {
	Height         uint64
	Hash           [32]byte
	CumulativeWork *big.Int
}

// ValidateHeader checks parent linkage, expected difficulty, timestamp rules,
// proof of work and cumulative work. It does not validate the block body,
// transactions, coinbase reward, Merkle root, or EVM state.
func ValidateHeader(header pow.Header, parent ParentContext, params Params, adjustedNow time.Time) (ValidatedHeader, error) {
	if parent.Height == math.MaxUint64 || parent.CumulativeWork == nil ||
		parent.CumulativeWork.Sign() < 0 || parent.Timestamp == 0 ||
		len(parent.AncestorTimestamps) == 0 ||
		parent.AncestorTimestamps[len(parent.AncestorTimestamps)-1] != parent.Timestamp {
		return ValidatedHeader{}, ErrInvalidParentContext
	}
	if header.PrevBlock != parent.Hash {
		return ValidatedHeader{}, ErrWrongParentHash
	}

	nextHeight := parent.Height + 1
	var actualTimespan time.Duration
	if params.Difficulty.RetargetInterval == 0 {
		return ValidatedHeader{}, pow.ErrInvalidDifficultyParams
	}
	if nextHeight%params.Difficulty.RetargetInterval == 0 {
		seconds := int64(parent.Timestamp) - int64(parent.RetargetWindowStartTimestamp)
		if seconds <= 0 || seconds > math.MaxInt64/int64(time.Second) {
			return ValidatedHeader{}, ErrInvalidParentContext
		}
		actualTimespan = time.Duration(seconds) * time.Second
	}

	expectedBits, err := pow.NextWorkRequired(parent.Bits, nextHeight, actualTimespan, params.Difficulty)
	if err != nil {
		return ValidatedHeader{}, err
	}
	if header.Bits != expectedBits {
		return ValidatedHeader{}, ErrUnexpectedDifficulty
	}
	if err := pow.ValidateTimestamp(header.Timestamp, parent.AncestorTimestamps, adjustedNow, params.MaxFutureDrift); err != nil {
		return ValidatedHeader{}, err
	}
	hash := header.Hash()
	if err := pow.CheckProofOfWork(hash, header.Bits, params.Difficulty.PowLimit); err != nil {
		return ValidatedHeader{}, err
	}
	chainWork, err := pow.AddChainWork(parent.CumulativeWork, header.Bits, params.Difficulty.PowLimit)
	if err != nil {
		return ValidatedHeader{}, err
	}
	return ValidatedHeader{Height: nextHeight, Hash: hash, CumulativeWork: chainWork}, nil
}
