package tokenomics

import "testing"

func TestSubsidyAtHeightBoundaries(t *testing.T) {
	cases := []struct {
		height uint64
		want   uint64
	}{
		{0, 0},
		{1, InitialSubsidyUnits},
		{BlocksPerEra, InitialSubsidyUnits},
		{BlocksPerEra + 1, InitialSubsidyUnits / 2},
		{2*BlocksPerEra + 1, InitialSubsidyUnits / 4},
	}
	for _, tc := range cases {
		if got := SubsidyAtHeight(tc.height); got != tc.want {
			t.Errorf("SubsidyAtHeight(%d) = %d, want %d", tc.height, got, tc.want)
		}
	}
}

func TestTotalScheduledMiningSubsidy(t *testing.T) {
	const want uint64 = 4_499_999_996_100_000 // 44,999,999.961 KPT
	if got := TotalScheduledMiningSubsidy(); got != want {
		t.Fatalf("TotalScheduledMiningSubsidy() = %d, want %d", got, want)
	}
	if got := TotalScheduledMiningSubsidy(); got > MiningAllocationCap {
		t.Fatalf("scheduled issuance %d exceeds mining cap %d", got, MiningAllocationCap)
	}
}

func TestSupplyAccounting(t *testing.T) {
	if GenesisAllocation+MiningAllocationCap != MaxSupplyUnits {
		t.Fatal("genesis allocation plus mining cap must equal maximum supply")
	}
	if got := MiningSubsidyCapRemaining(0); got != MiningAllocationCap {
		t.Fatalf("remaining at zero = %d", got)
	}
	if got := MiningSubsidyCapRemaining(MiningAllocationCap - 1); got != 1 {
		t.Fatalf("remaining at cap-1 = %d, want 1", got)
	}
	if got := MiningSubsidyCapRemaining(MiningAllocationCap); got != 0 {
		t.Fatalf("remaining at cap = %d, want 0", got)
	}
	if got := MiningSubsidyCapRemaining(MiningAllocationCap + 1); got != 0 {
		t.Fatalf("remaining above cap = %d, want 0", got)
	}
}

func TestSubsidyEventuallyReachesZero(t *testing.T) {
	if got := SubsidyAtHeight(64 * BlocksPerEra); got != 0 {
		t.Fatalf("expected zero subsidy after all non-zero eras, got %d", got)
	}
}

func TestCappedMiningSubsidy(t *testing.T) {
	if got := CappedMiningSubsidy(1, 0); got != InitialSubsidyUnits {
		t.Fatalf("first block subsidy = %d, want %d", got, InitialSubsidyUnits)
	}
	if got := CappedMiningSubsidy(1, MiningAllocationCap-7); got != 7 {
		t.Fatalf("subsidy near cap = %d, want 7", got)
	}
	if got := CappedMiningSubsidy(1, MiningAllocationCap); got != 0 {
		t.Fatalf("subsidy at cap = %d, want 0", got)
	}
	if got := CappedMiningSubsidy(1, MiningAllocationCap+1); got != 0 {
		t.Fatalf("subsidy above cap = %d, want 0", got)
	}
	if got := CappedMiningSubsidy(0, 0); got != 0 {
		t.Fatalf("genesis subsidy = %d, want 0", got)
	}
}
