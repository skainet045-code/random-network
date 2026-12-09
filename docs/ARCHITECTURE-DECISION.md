# KRYPTON architecture decision record (draft)

Status: investigation in progress; no production architecture selected.

## Requirements to satisfy

- Independent Layer 1 with its own genesis, chain ID, native asset KPT and monetary policy.
- SHA-256d proof of work suitable for Bitcoin-compatible ASICs.
- Target block interval of 600 seconds.
- EVM-compatible execution and Solidity contracts.
- Gas paid in KPT.
- Maximum issuance ceiling of 50,000,000 KPT, subject to the integer subsidy rules in TOKENOMICS.md.

## Candidate A — Bitcoin-style PoW core plus a separately integrated EVM

Advantages:
- Natural fit for SHA-256d, ASIC mining, Bitcoin-style block headers and accumulated-work chain selection.
- Keeps the base-layer consensus model explicit and independently testable.

Risks:
- EVM execution is not native to Bitcoin Core. A state model, deterministic execution, account/UTXO interaction, gas accounting, reorg rollback, RPC and wallet compatibility all need careful integration.
- This is a substantial protocol engineering project, not a simple configuration change or routine Bitcoin fork.

## Candidate B — Adapt an existing EVM-capable SHA-256d PoW implementation

Rootstock is a useful technical reference: its documentation describes double-SHA-256 merged mining with Bitcoin miners and an EVM-compatible Rootstock Virtual Machine. However, Rootstock is a Bitcoin sidechain with its own peg and merge-mining model. It is not a drop-in independent KRYPTON base chain, and copying its architecture would introduce external Bitcoin dependency and bridge/peg security questions.

Potential path:
- Study Rootstock's open architecture, consensus and EVM integration.
- Determine whether a fork can safely replace its Bitcoin anchoring/peg assumptions with KRYPTON's own genesis, chain selection, difficulty and native issuance.
- Treat this as a feasibility study; do not assume the conversion is small or safe.

## Candidate C — Custom Go implementation

Advantages:
- Maximum control over protocol, data model and integration.
- Can be designed around KRYPTON requirements from the start.

Risks:
- Highest security and maintenance burden.
- Requires original networking, consensus, state execution, storage, mining interfaces, RPC, wallet and upgrade machinery.
- Not appropriate to claim production readiness without extensive independent review.

## Preliminary recommendation

Do not build on Cosmos SDK + CometBFT for the current requirements: CometBFT is a BFT validator consensus engine and does not provide Bitcoin-style SHA-256d PoW.

Run a bounded feasibility comparison of Candidate A and Candidate B before committing to either. Candidate B (Rootstock as a reference, not as a ready-made base) deserves first inspection because it demonstrates that SHA-256d merged mining and EVM execution can coexist. Candidate A may better preserve the requirement for an independent PoW network without a Bitcoin peg. Candidate C should remain a last resort.

## Decision gates

A candidate must demonstrate, in a reproducible prototype:
1. Deterministic SHA-256d header validation and cumulative-work fork choice.
2. Difficulty adjustment and timestamp rules with adversarial/reorg tests.
3. Deterministic EVM state transitions and rollback/replay on reorganizations.
4. KPT gas fee accounting and integer-only subsidy enforcement.
5. Node-to-node synchronization, transaction propagation and mining/pool interfaces.
6. Compatibility tests for Solidity, JSON-RPC, chain ID, MetaMask, Hardhat and Foundry.
7. A credible security-maintenance plan, upstream license review and independent audit path.

No candidate is approved until the above gates and a threat model are reviewed. This ADR is not a launch or security claim.


## Evidence from the Rootstock reference review

The official Rootstock architecture documentation describes three linked pillars: Bitcoin merged mining, the PowPeg BTC/rBTC bridge, and the EVM-compatible Rootstock Virtual Machine. Its merged-mining guide confirms that miners reuse Bitcoin's double-SHA-256 work and commit Rootstock block information into Bitcoin coinbase data.

References:
- Rootstock architecture: https://dev.rootstock.io/developers/blockchain-essentials/rootstock-essentials/rootstock-architecture/
- Rootstock merged mining: https://dev.rootstock.io/concepts/foundations/merged-mining/
- Rootstock node source: https://github.com/rsksmart/rskj/

Conclusion for KRYPTON: Rootstock is a valuable implementation reference for EVM + SHA-256d merged mining, but adopting it unchanged would not satisfy the stated requirement for an independently mined KRYPTON network. It imports Bitcoin mining participation and bridge/peg assumptions. No production base-chain candidate is approved by this review.

## Next engineering experiment

Build a small, isolated feasibility spike before selecting a production client:
- Evaluate a Bitcoin-derived independent PoW base chain with an EVM execution adapter.
- Separately inspect the RSKj consensus/execution boundary to estimate what would need replacement to remove Bitcoin merge-mining and PowPeg dependencies.
- Compare reorganization rollback, deterministic state execution, block construction, mining-pool interfaces, and test coverage.
- Do not copy consensus code into KRYPTON until license obligations, threat model, upstream maintenance and test vectors are reviewed.
