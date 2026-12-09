// Package tokenomics contains deterministic, integer-only KPT issuance rules.
package tokenomics

const (
	SmallestUnitsPerKPT uint64 = 100_000_000
	BlocksPerEra        uint64 = 210_000

	MaxSupplyUnits      uint64 = 5_000_000_000_000_000
	GenesisAllocation   uint64 = 500_000_000_000_000
	MiningAllocationCap uint64 = 4_500_000_000_000_000
	InitialSubsidyUnits uint64 = 10_714_285_714
)

// SubsidyAtHeight returns the block subsidy in smallest KPT units.
// Height 0 is reserved for genesis and has no mining subsidy.
// The first mined block is height 1. Each new era begins after exactly
// BlocksPerEra blocks. Integer right-shift implements floor-halving.
func SubsidyAtHeight(height uint64) uint64 {
	if height == 0 {
		return 0
	}
	era := (height - 1) / BlocksPerEra
	if era >= 64 {
		return 0
	}
	return InitialSubsidyUnits >> era
}

// TotalScheduledMiningSubsidy returns the sum of all non-zero era subsidies.
// It is a parameter calculation, not mutable chain state.
func TotalScheduledMiningSubsidy() uint64 {
	var total uint64
	for era := uint64(0); era < 64; era++ {
		reward := InitialSubsidyUnits >> era
		if reward == 0 {
			break
		}
		total += reward * BlocksPerEra
	}
	return total
}

// MiningSubsidyCapRemaining reports how much of the mining allocation cap
// remains after cumulative subsidy issuance. Consensus code must reject any
// block that would make cumulative issuance exceed MiningAllocationCap.
func MiningSubsidyCapRemaining(issued uint64) uint64 {
	if issued >= MiningAllocationCap {
		return 0
	}
	return MiningAllocationCap - issued
}

// CappedMiningSubsidy returns the maximum subsidy a block may claim after
// accounting for cumulative mining issuance. Consensus validation must pass
// the chain's authenticated cumulative issuance; this helper does not track it.
func CappedMiningSubsidy(height, cumulativeIssued uint64) uint64 {
	scheduled := SubsidyAtHeight(height)
	remaining := MiningSubsidyCapRemaining(cumulativeIssued)
	if scheduled > remaining {
		return remaining
	}
	return scheduled
}
