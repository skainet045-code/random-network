# KRYPTON SHA-256d header profile (provisional)

## Status

This document describes a deterministic reference profile implemented in
`internal/pow`. It is **not an approved production consensus specification**.
No KRYPTON network, genesis block, difficulty schedule, peer protocol, or mining
system is implemented by this package.

## Header encoding

The reference header is exactly 80 bytes:

| Offset | Size | Field | Encoding |
|---:|---:|---|---|
| 0 | 4 | version | signed 32-bit, little-endian |
| 4 | 32 | previous block hash | 32 serialized bytes |
| 36 | 32 | Merkle root | 32 serialized bytes |
| 68 | 4 | timestamp | unsigned 32-bit, little-endian |
| 72 | 4 | compact target (bits) | unsigned 32-bit, little-endian |
| 76 | 4 | nonce | unsigned 32-bit, little-endian |

The header digest is SHA-256(SHA-256(header bytes)). The returned digest is
kept in raw SHA-256 byte order. For the proof-of-work integer comparison, the
32 digest bytes are interpreted as a little-endian unsigned 256-bit integer.

## Compact target

The reference decoder follows the Bitcoin-style compact exponent/mantissa
representation and rejects zero, negative, overflowing, and wider-than-256-bit
targets. A caller must also supply the network proof-of-work limit; a decoded
target above that limit is invalid.

## Test vector

The test suite includes the published Bitcoin genesis-header serialization
and hash vector as a serialization/hash regression vector. This checks byte
layout and SHA-256d mechanics only; it does not make KRYPTON Bitcoin-compatible
or select Bitcoin's network parameters.

## Still undecided before consensus use

- Whether this header layout is adopted unchanged.
- Canonical compact-target encoding policy and exact invalid-target rules.
- Difficulty adjustment algorithm, retarget interval, timestamp bounds and
  median-time-past rules.
- Chainwork accumulation and fork-choice/reorganization behavior.
- Genesis header, network proof-of-work limit and all network constants.
- Block body format, transaction commitment and Merkle-tree rules.
- How EVM execution state is reverted/replayed during chain reorganizations.

These choices require a reviewed protocol specification and cross-implementation
test vectors before mining or block validation can be considered production-ready.
