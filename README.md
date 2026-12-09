# KRYPTON

KRYPTON is a planned independent Layer 1 blockchain and smart-contract platform.

## Project goals

- Native coin: KPT
- Independent proof-of-work network
- ASIC-oriented SHA-256d mining (planned; consensus implementation not yet selected)
- Target block interval: 10 minutes
- Planned EVM compatibility and Solidity smart contracts
- User-issued tokens and decentralized applications
- Gas fees paid in KPT
- Wallet, RPC API, and block explorer

## Proposed monetary parameters

- Maximum supply ceiling: 50,000,000 KPT
- Proposed genesis allocation: 5,000,000 KPT (10%)
- Mining subsidy cap: 45,000,000 KPT (90%)
- Initial block subsidy: 107.14285714 KPT
- Halving interval: 210,000 blocks
- Smallest unit assumed by the current arithmetic module: 0.00000001 KPT

The integer-only subsidy schedule is implemented as an isolated Go package with unit tests. A provisional 80-byte SHA-256d header/hash package now includes compact-target validation, configurable periodic retargeting, block-work and cumulative-chainwork calculations, fork-choice comparison, and timestamp helpers, all with tests. An initial `internal/chain` validator now combines parent-link checks, expected difficulty, timestamp rules, proof-of-work verification and cumulative-work calculation against caller-supplied validated parent context. These remain reference components, not a functioning node. Under floor-halving in smallest units, scheduled mining subsidies total 44,999,999.961 KPT; the 0.039 KPT remainder stays unissued. A capped per-block subsidy helper exists, but the hard cap still must be enforced by consensus block validation and persistent chain state. See [tokenomics](docs/TOKENOMICS.md).

## Development

Requires Go 1.25 or newer.

```sh
go test ./...
go vet ./...
go run ./cmd/kryptond version
```

GitHub Actions runs formatting, tests and vet on pushes and pull requests.

## Current status

Early development only. The repository has tokenomics and PoW reference packages, an initial parent-context header-validation layer, and a non-production CLI scaffold. There is no functioning KRYPTON consensus, mining, EVM, wallet, public test network, mainnet, or tradable KPT coin.

See the [provisional PoW header profile](docs/POW-HEADER-PROFILE.md), [project brief](docs/KRYPTON-PROJECT-BRIEF.md), [architecture review](docs/ARCHITECTURE-DECISION.md), and [architecture status](docs/ARCHITECTURE.md).
