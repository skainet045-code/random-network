# KRYPTON SHA-256d proof-of-work profile (provisional)

## Status and scope

This is a deterministic reference profile, not an approved production
consensus specification. Its Go primitives are not yet connected to a node,
block database, peer protocol, miner, or EVM state machine.

## Header and hashing

The reference header is exactly 80 bytes: version (4), previous block hash
(32), Merkle root (32), timestamp (4), compact target (4), nonce (4).
Multi-byte integers are little-endian. The digest is SHA-256(SHA-256(header)).
Raw digest bytes are interpreted as a little-endian uint256 for proof-of-work.

## Compact targets

The implementation decodes and encodes Bitcoin-style compact targets.
Targets must be positive, fit in 256 bits, and not exceed the configured
network proof-of-work limit. The current decoder rejects negative and
overflowing values. A stricter canonical-encoding policy still needs to be
specified for consensus use.

## Difficulty adjustment proposal

The reference algorithm is a periodic retarget:
- configurable target spacing and retarget interval;
- preserve previous compact target between retarget boundaries;
- at a boundary, multiply the previous target by actual elapsed window time,
  divided by the target window duration;
- clamp elapsed time to between one quarter and four times the target window;
- cap the result at the network proof-of-work limit.

This is a proposed starting rule only. Retarget interval, timestamp source,
boundary-height convention, genesis difficulty, and any emergency difficulty
rule must be explicitly adopted before launch. The package does not implement
testnet-style minimum-difficulty exceptions.

## Chainwork and fork choice

Per-block work is floor(2^256/(target+1)). Cumulative chainwork is the sum of
per-block work from genesis. The candidate branch with strictly greater
cumulative work is preferred; ties retain the current tip. This primitive
does not validate ancestry, block validity, finality, or reorganization safety.
A full node must validate every block on the candidate branch before switching.

## Timestamp rules

The helper computes the median of supplied ancestor timestamps and requires a
new block timestamp to be strictly greater. It also rejects timestamps beyond
a configurable future drift relative to the node's adjusted clock. The exact
ancestor window size, clock adjustment method, future-drift allowance and
time source must be fixed in the final protocol.

## Bitcoin genesis vector

Tests include the Bitcoin genesis-header serialization and SHA-256d hash as a
regression vector for byte layout and hashing only. This does not make KRYPTON
Bitcoin-compatible or select Bitcoin's network parameters.

## Still required before production consensus

- approve the header and transaction/block-body formats;
- specify canonical compact-target rules and all difficulty parameters;
- choose genesis block, network magic, chain ID and PoW limit;
- define median-time-past window, clock discipline and retarget edge cases;
- integrate header checks against authenticated parent context (an initial stateless integration helper now exists), then implement ancestry validation, persistent cumulative work and safe reorgs;
- specify coinbase/issuance validation and enforce the mining allocation cap;
- define transaction format, signature rules, mempool and fee market;
- define EVM execution, state commitments and rollback/replay on reorg;
- build peer networking, storage, RPC, miner interface and wallet;
- add cross-implementation vectors, fuzz/property tests, multi-node tests,
  reproducible builds and independent security review.

An initial `internal/chain` helper now checks parent linkage, expected difficulty, timestamp rules, proof of work and cumulative work against caller-supplied parent context. It does not validate block bodies or persistent chain state. No mining, wallet, public testnet or mainnet is delivered by this profile.
