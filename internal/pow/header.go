// Package pow contains reference primitives for KRYPTON's proposed
// SHA-256d proof-of-work design. These primitives are not yet wired into a
// consensus engine and do not by themselves define a complete blockchain.
package pow

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math/big"
)

const HeaderSize = 80

var (
	ErrInvalidCompactTarget = errors.New("invalid compact proof-of-work target")
	ErrTargetAboveLimit     = errors.New("proof-of-work target exceeds network limit")
	ErrInsufficientWork     = errors.New("header hash does not meet proof-of-work target")
)

// Header is an 80-byte Bitcoin-style reference header. Hash fields contain
// their 32 serialized bytes; numeric fields are serialized little-endian.
// This layout is a proposed KRYPTON starting point, not a finalized protocol.
type Header struct {
	Version    int32
	PrevBlock  [32]byte
	MerkleRoot [32]byte
	Timestamp  uint32
	Bits       uint32
	Nonce      uint32
}

// Serialize returns the exact 80-byte header encoding.
func (h Header) Serialize() [HeaderSize]byte {
	var out [HeaderSize]byte
	binary.LittleEndian.PutUint32(out[0:4], uint32(h.Version))
	copy(out[4:36], h.PrevBlock[:])
	copy(out[36:68], h.MerkleRoot[:])
	binary.LittleEndian.PutUint32(out[68:72], h.Timestamp)
	binary.LittleEndian.PutUint32(out[72:76], h.Bits)
	binary.LittleEndian.PutUint32(out[76:80], h.Nonce)
	return out
}

// Hash returns SHA256(SHA256(serialized header)) in raw digest byte order.
// For conventional block-hash display, callers reverse these 32 bytes.
func (h Header) Hash() [32]byte {
	serialized := h.Serialize()
	first := sha256.Sum256(serialized[:])
	return sha256.Sum256(first[:])
}

// DecodeCompactTarget decodes the Bitcoin-style compact unsigned target.
// It rejects zero, negative and >256-bit/overflowing targets.
func DecodeCompactTarget(compact uint32) (*big.Int, error) {
	size := uint(compact >> 24)
	word := compact & 0x007fffff
	negative := word != 0 && compact&0x00800000 != 0
	overflow := word != 0 && (size > 34 || (word > 0xff && size > 33) || (word > 0xffff && size > 32))
	if word == 0 || negative || overflow {
		return nil, ErrInvalidCompactTarget
	}

	target := new(big.Int).SetUint64(uint64(word))
	if size <= 3 {
		target.Rsh(target, 8*(3-size))
	} else {
		target.Lsh(target, 8*(size-3))
	}
	if target.Sign() <= 0 || target.BitLen() > 256 {
		return nil, ErrInvalidCompactTarget
	}
	return target, nil
}

// CheckProofOfWork checks a raw SHA-256d digest against compact target bits
// and the configured network proof-of-work limit. powLimit must be positive.
func CheckProofOfWork(hash [32]byte, bits uint32, powLimit *big.Int) error {
	if powLimit == nil || powLimit.Sign() <= 0 || powLimit.BitLen() > 256 {
		return ErrTargetAboveLimit
	}
	target, err := DecodeCompactTarget(bits)
	if err != nil {
		return err
	}
	if target.Cmp(powLimit) > 0 {
		return ErrTargetAboveLimit
	}

	// SHA-256d digest bytes are interpreted as a little-endian uint256,
	// matching the conventional Bitcoin-style proof-of-work comparison.
	hashValue := new(big.Int).SetBytes(reverse(hash[:]))
	if hashValue.Cmp(target) > 0 {
		return ErrInsufficientWork
	}
	return nil
}

func reverse(in []byte) []byte {
	out := make([]byte, len(in))
	for i := range in {
		out[len(in)-1-i] = in[i]
	}
	return out
}
