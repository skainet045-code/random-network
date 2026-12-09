# KRYPTON tokenomics — arithmetic review

Status: proposed monetary schedule; not yet consensus code.

## Targets

- Maximum supply: 50,000,000 KPT.
- Genesis allocation target: 5,000,000 KPT.
- Mining subsidy cap: 45,000,000 KPT.
- Initial subsidy: 107.14285714 KPT per block.
- Halving interval: 210,000 blocks.
- Smallest unit assumed for this calculation: 0.00000001 KPT (100,000,000 units per KPT).
- Each new era halves the per-block subsidy using integer division in smallest units.

## Arithmetic

The first 210,000-block era issues approximately 22,500,000 KPT. Because every later era pays half the previous era's subsidy, the ideal infinite geometric series totals approximately 45,000,000 KPT, not 22,500,000 KPT.

With integer smallest units and floor division at each halving:
- Initial subsidy in smallest units: 10,714,285,714.
- There are 34 eras with a non-zero per-block subsidy.
- Total scheduled mining issuance across those eras: 4,499,999,996,100,000 smallest units = 44,999,999.961 KPT.
- Difference from the 45,000,000 KPT mining cap: 0.039 KPT.

This means the proposed initial subsidy is mathematically consistent with a 45,000,000 KPT mining allocation to within a small rounding remainder. The earlier rough description must not be interpreted as a promise that every last fractional unit is automatically emitted.

## Consensus rules still required

Before coding consensus, explicitly specify:
1. Subsidy is computed only with integer smallest units; floating-point arithmetic is forbidden.
2. Exact halving boundary (which block begins each new era).
3. Hard cumulative mining issuance cap of 45,000,000 KPT, checked against chain state.
4. Treatment of the 0.039 KPT rounding remainder: leave it permanently unissued (recommended simplest rule) or define an explicit final adjustment. Never silently exceed the cap.
5. Whether the 5,000,000 KPT genesis allocation is created at genesis, its recipient address, vesting/lock, custody and disclosure.
6. Fees are not new issuance; they are transfers paid by users and may be collected by miners under the block rules.

## Important distinction

A 50,000,000 KPT maximum supply is a hard ceiling, not a guarantee that exactly 50,000,000 KPT will ever circulate. Under the simple integer-halving rule above, total scheduled issuance is 49,999,999.961 KPT if the full 5,000,000 KPT genesis allocation is created. The remaining 0.039 KPT stays unissued unless a transparent consensus rule says otherwise.

No coins are issued by this document. The values remain proposed parameters until implemented, tested and reviewed.


## Initial Go implementation

The repository now includes `internal/tokenomics` with integer-only subsidy calculation, explicit height/halving boundaries, total scheduled issuance calculation, a remaining-cap helper, and unit tests. Height 0 is reserved for genesis; mined block heights begin at 1. The first era covers heights 1 through 210,000 inclusive; the next era begins at 210,001.

This package is an isolated arithmetic foundation. It is not yet connected to block validation, chain state, transaction processing, or consensus. The eventual consensus implementation must enforce cumulative issuance against the mining cap using validated chain state; a helper function alone does not enforce consensus rules.
