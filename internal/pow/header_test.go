package pow

import (
	"encoding/hex"
	"errors"
	"math/big"
	"testing"
)

func TestHeaderSerializationAndBitcoinGenesisVector(t *testing.T) {
	var h Header
	h.Version = 1
	h.MerkleRoot, _ = decode32("3ba3edfd7a7b12b27ac72c3e67768f617fc81bc3888a51323a9fb8aa4b1e5e4a")
	h.Timestamp = 1231006505
	h.Bits = 0x1d00ffff
	h.Nonce = 2083236893

	serialized := h.Serialize()
	if len(serialized) != HeaderSize {
		t.Fatalf("serialized header length = %d, want %d", len(serialized), HeaderSize)
	}
	if got := hex.EncodeToString(serialized[:4]); got != "01000000" {
		t.Fatalf("version bytes = %s", got)
	}
	if got := hex.EncodeToString(serialized[68:80]); got != "29ab5f49ffff001d1dac2b7c" {
		t.Fatalf("timestamp/bits/nonce bytes = %s", got)
	}

	hash := h.Hash()
	if got := hex.EncodeToString(reverse(hash[:])); got != "000000000019d6689c085ae165831e934ff763ae46a2a6c172b3f1b60a8ce26f" {
		t.Fatalf("genesis header hash = %s", got)
	}
}

func TestDecodeCompactTarget(t *testing.T) {
	target, err := DecodeCompactTarget(0x1d00ffff)
	if err != nil {
		t.Fatal(err)
	}
	want := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 224), new(big.Int).Lsh(big.NewInt(1), 208))
	if target.Cmp(want) != 0 {
		t.Fatalf("target = %x, want %x", target, want)
	}
}

func TestDecodeCompactTargetRejectsInvalidValues(t *testing.T) {
	for _, bits := range []uint32{0, 0x1d80ffff, 0x23000001, 0x22000100} {
		if _, err := DecodeCompactTarget(bits); !errors.Is(err, ErrInvalidCompactTarget) {
			t.Errorf("DecodeCompactTarget(%08x) error = %v", bits, err)
		}
	}
}

func TestCheckProofOfWorkLimitAndHash(t *testing.T) {
	target, err := DecodeCompactTarget(0x207fffff)
	if err != nil {
		t.Fatal(err)
	}
	limit := new(big.Int).Set(target)
	var zeroHash [32]byte
	if err := CheckProofOfWork(zeroHash, 0x207fffff, limit); err != nil {
		t.Fatalf("zero hash should meet target: %v", err)
	}
	if err := CheckProofOfWork(zeroHash, 0x207fffff, new(big.Int).Sub(limit, big.NewInt(1))); !errors.Is(err, ErrTargetAboveLimit) {
		t.Fatalf("expected target-limit error, got %v", err)
	}
	var highHash [32]byte
	for i := range highHash {
		highHash[i] = 0xff
	}
	if err := CheckProofOfWork(highHash, 0x207fffff, limit); !errors.Is(err, ErrInsufficientWork) {
		t.Fatalf("expected insufficient-work error, got %v", err)
	}
}

func decode32(s string) ([32]byte, error) {
	var out [32]byte
	b, err := hex.DecodeString(s)
	if err != nil {
		return out, err
	}
	copy(out[:], b)
	return out, nil
}
