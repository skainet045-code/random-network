# KRYPTON — architecture status

KRYPTON is planned as an independent Layer 1 using proof of work, SHA-256d ASIC-oriented mining, a 600-second target block interval, and an EVM-compatible execution environment.

## Important correction

The previous RANDOM Network proposal named Cosmos SDK + CometBFT. CometBFT is a BFT validator consensus engine; it does not by itself provide Bitcoin-style SHA-256 proof-of-work. Therefore, Cosmos SDK + CometBFT is not treated as the selected KRYPTON consensus stack.

An architecture decision record is required before implementation. Candidate directions:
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
- Initial subsidy target: approximately 107.14285714 KPT; exact integer-unit schedule and hard issuance cap are pending.
- Fees paid in KPT.
- Planned EVM/Solidity, user-issued tokens, dApps, wallet, RPC and explorer.

## Delivery and security gates

Require deterministic consensus tests, integration and fuzz tests, reproducible builds, a private multi-node development network, independent security review, operational documentation, and wallet/RPC compatibility testing. A public testnet is strongly recommended before mainnet.

## Current status

Planning and scaffolding only. No functioning KRYPTON node or network is available. See [KRYPTON project brief](KRYPTON-PROJECT-BRIEF.md).
