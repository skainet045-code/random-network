# KRYPTON — project brief

Status: planning / repository scaffolding. This document records intended requirements; it is not a consensus specification and does not mean these features exist.

## Product
- Project/network: KRYPTON
- Native asset: KPT
- Independent Layer 1
- Intended consensus: proof of work
- Intended mining hash: SHA-256d, ASIC-oriented
- Target block interval: 600 seconds
- Planned execution: EVM-compatible smart contracts and Solidity
- Planned ecosystem: KPT gas fees, user-issued tokens, wallets, RPC, explorer and dApps. DEX/NFT functionality is a later ecosystem milestone, not a launch dependency.

## Monetary design targets

| Parameter | Target |
|---|---:|
| Maximum supply | 50,000,000 KPT |
| Proposed genesis/creator allocation | 5,000,000 KPT (10%) |
| Mining subsidy cap | 45,000,000 KPT (90%) |
| Initial subsidy | 107.14285714 KPT |
| Halving interval | 210,000 blocks |

A fixed-point arithmetic review is recorded in [TOKENOMICS.md](TOKENOMICS.md). Under an 8-decimal smallest unit and floor-halving each era, the proposed subsidy schedule emits 44,999,999.961 KPT in total mining rewards, leaving 0.039 KPT unissued. The protocol must enforce a hard 45,000,000 KPT mining cap. The remaining rounding amount should stay unissued unless a separately specified consensus rule explicitly handles it.

Before implementation, define the exact halving boundary and implement all subsidy calculations with integer arithmetic only. The creator allocation is not implemented. Before genesis, decide its recipient, custody, vesting/lock schedule, disclosure and recovery policy. Never put private keys or seed phrases in this repository.

## Critical architecture decision

The earlier repository plan mentioned Cosmos SDK + CometBFT. That stack normally provides BFT validator consensus; it does not automatically implement Bitcoin-style SHA-256 proof-of-work. It is not the selected KRYPTON consensus architecture.

Evaluate at least:
1. A PoW-first chain with an EVM execution layer.
2. An EVM-compatible PoW client/framework adapted into an independent network.
3. A custom Go implementation (highest engineering and audit burden).

The decision must cover fork choice, difficulty adjustment, reorg policy, EVM state transitions, chain ID, fee market, block gas limits, finality assumptions, networking, mining software, wallet compatibility and upgrade governance. Do not combine CometBFT and PoW casually or claim Ethereum compatibility before conformance tests pass.

## Security and launch gates

Before mainnet: reproducible builds; versioned consensus and monetary rules; unit, integration, property-based, fuzz and adversarial tests; private multi-node development network; independent consensus/cryptography/EVM review; operations, monitoring, backups, incident response and upgrade procedures; wallet/RPC/explorer interoperability; legal, tax and operational review. A public testnet is strongly recommended before mainnet even if initial development is private.

## Milestones
1. Freeze requirements and protocol decisions.
2. Compare candidate PoW/EVM architectures and publish an architecture decision record.
3. Implement a minimal node and deterministic consensus tests.
4. Implement transaction validation, KPT accounting, subsidy enforcement and fees.
5. Integrate and test EVM execution.
6. Build mining, wallet, RPC, explorer and operator tooling.
7. Run private then public test networks; fix issues and obtain external audits.
8. Only then consider mainnet.

## Honest project status

The repository contains early scaffolding and planning files only. It is not a working blockchain. There is no functioning node, mining, EVM, wallet, public testnet, mainnet or tradable KPT asset.
