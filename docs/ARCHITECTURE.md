# KRYPTON — architecture status

KRYPTON is planned as an independent Layer 1 using proof of work, SHA-256d ASIC-oriented mining, a 600-second target block interval, and an EVM-compatible execution environment.

## Important correction

The previous RANDOM Network proposal named Cosmos SDK + CometBFT. CometBFT is a BFT validator consensus engine; it does not by itself provide Bitcoin-style SHA-256 proof-of-work. Therefore, Cosmos SDK + CometBFT is not treated as the selected KRYPTON consensus stack.

A provisional reference package now defines an 80-byte Bitcoin-style header layout, SHA-256d hashing, compact-target decoding and proof-of-work comparison. This is a technical prototype only; it is not wired into consensus. See [POW-HEADER-PROFILE.md](POW-HEADER-PROFILE.md). An architecture decision record is still required before network implementation. Candidate directions:
- PoW-first chain with an EVM execution layer.
- Adaptation of an existing EVM-compatible PoW client/framework into an independent network.
- Custom Go implementation, with the highest implementation and audit burden.

The decision must address fork choice, difficulty adjustment, reorg policy, EVM state transitions, chain ID, gas/fee rules, block limits, mining software, peer networking, wallet interoperability, and upgrade governance.

## Product requirements

- Native coin: KPT.
- Maximum supply target: 50,000,000 KPT.
- Proposed genesis allocation: 5,000,000 KPT (10%); recipient and vesting are undecided.
- Mining allocation target: 45,000,000 KPT (90%).
- Target block interval: 600 seconds.
- Halving interval: 210,000 blocks.
- Initial subsidy: 107.14285714 KPT under the current integer-unit schedule; scheduled mining issuance is 44,999,999.961 KPT, with a consensus-enforced 45,000,000 KPT mining cap still to be implemented.
- Fees paid in KPT.
- Planned EVM/Solidity, user-issued tokens, dApps, wallet, RPC and explorer.

## Delivery and security gates

Require deterministic consensus tests, integration and fuzz tests, reproducible builds, a private multi-node development network, independent security review, operational documentation, and wallet/RPC compatibility testing. A public testnet is strongly recommended before mainnet.

## Current status

Planning and scaffolding only. Tokenomics and SHA-256d reference primitives (header hashing, compact targets, periodic retarget calculation, chainwork, fork-choice comparison and timestamp checks) have isolated unit tests, but are not connected to a functioning KRYPTON node or network. See [KRYPTON project brief](KRYPTON-PROJECT-BRIEF.md).
