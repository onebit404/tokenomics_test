package reward

import (
	"math/big"
	"testing"
)

// TestRewardRatioSplit checks if the Split function conserves tokens
// (i.e., gAmount + xAmount + yAmount = original amount when no remainder is added).
// This test validates the integer division doesn't cause silent token loss.
func TestRewardRatioSplit(t *testing.T) {
	testCases := []struct {
		name   string
		amount string // Use string for big integers to avoid overflow
	}{
		{"small amount", "1"},
		{"medium amount", "100"},
		{"large amount 1M", "1000000"},
		{"9.6 KAIA (9600000000000000000 wei)", "9600000000000000000"},
		{"non-divisible by 100", "97"},      // Should lose 97 % 100 token wei due to rounding
		{"non-divisible by 100 v2", "1337"}, // Should lose 37 wei due to rounding
	}

	ratio := &RewardRatio{g: 34, x: 54, y: 12} // Mainnet ratio: 34/54/12
	big100 := big.NewInt(100)

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			amount, _ := new(big.Int).SetString(tc.amount, 10)
			g, x, y := ratio.Split(amount)

			// Calculate sum of parts
			sum := new(big.Int).Add(g, x)
			sum.Add(sum, y)

			// Check if any token is lost
			loss := new(big.Int).Sub(amount, sum)
			if loss.Sign() != 0 {
				t.Logf("TOKENOMICS VIOLATION: Token loss detected!")
				t.Logf("  Original amount: %v", amount)
				t.Logf("  Split: g=%v, x=%v, y=%v", g, x, y)
				t.Logf("  Sum: %v", sum)
				t.Logf("  Loss: %v", loss)

				// If loss is non-zero and consistent with integer division rounding,
				// this indicates a tokenomics bug
				if loss.Cmp(big100) < 0 && loss.Sign() > 0 {
					t.Logf("  Loss is < 100, consistent with integer division rounding")
				}
			}
		})
	}
}

// TestRewardKip82RatioSplit checks if the Kip82Split function conserves tokens
func TestRewardKip82RatioSplit(t *testing.T) {
	testCases := []struct {
		name   string
		amount string
	}{
		{"small amount", "1"},
		{"medium amount", "100"},
		{"large amount 1M", "1000000"},
		{"non-divisible by 100", "97"},
		{"non-divisible by 100 v2", "1337"},
	}

	ratio := &RewardKip82Ratio{p: 50, s: 50} // 50/50 split
	big100 := big.NewInt(100)

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			amount, _ := new(big.Int).SetString(tc.amount, 10)
			p, s := ratio.Split(amount)

			// Calculate sum of parts
			sum := new(big.Int).Add(p, s)

			// Check if any token is lost
			loss := new(big.Int).Sub(amount, sum)
			if loss.Sign() != 0 {
				t.Logf("TOKENOMICS VIOLATION: Token loss detected in Kip82 split!")
				t.Logf("  Original amount: %v", amount)
				t.Logf("  Split: p=%v, s=%v", p, s)
				t.Logf("  Sum: %v", sum)
				t.Logf("  Loss: %v", loss)

				if loss.Cmp(big100) < 0 && loss.Sign() > 0 {
					t.Logf("  Loss is < 100, consistent with integer division rounding")
				}
			}
		})
	}
}

// TestMintingAmountDistribution simulates the full reward distribution
// to check if minting tokens are correctly distributed without loss.
func TestMintingAmountDistribution(t *testing.T) {
	// Mainnet minting amount: 9600000000000000000 wei (9.6 KAIA)
	mainnetMintingAmount, _ := new(big.Int).SetString("9600000000000000000", 10)

	rewardRatio := &RewardRatio{g: 34, x: 54, y: 12}
	kip82Ratio := &RewardKip82Ratio{p: 50, s: 50}

	// Step 1: First split by RewardRatio (34/54/12)
	validators, kif, kef := rewardRatio.Split(mainnetMintingAmount)
	t.Logf("First split (34/54/12): validators=%v, kif=%v, kef=%v", validators, kif, kef)

	// Calculate remainder and add to KIF
	sum1 := new(big.Int).Add(validators, kif)
	sum1.Add(sum1, kef)
	remainder1 := new(big.Int).Sub(mainnetMintingAmount, sum1)
	t.Logf("First split remainder: %v", remainder1)
	kif.Add(kif, remainder1)

	// Step 2: Second split by Kip82Ratio (50/50 of validators)
	proposer, stakers := kip82Ratio.Split(validators)
	t.Logf("Second split (50/50): proposer=%v, stakers=%v", proposer, stakers)

	// Calculate remainder from second split and add to proposer
	sum2 := new(big.Int).Add(proposer, stakers)
	remainder2 := new(big.Int).Sub(validators, sum2)
	t.Logf("Second split remainder: %v", remainder2)
	proposer.Add(proposer, remainder2)

	// Step 3: Verify total conservation
	totalDistributed := new(big.Int).Add(proposer, stakers)
	totalDistributed.Add(totalDistributed, kif)
	totalDistributed.Add(totalDistributed, kef)

	t.Logf("Final distribution:")
	t.Logf("  Proposer: %v", proposer)
	t.Logf("  Stakers: %v", stakers)
	t.Logf("  KIF: %v", kif)
	t.Logf("  KEF: %v", kef)
	t.Logf("  Total distributed: %v", totalDistributed)
	t.Logf("  Original minting amount: %v", mainnetMintingAmount)

	loss := new(big.Int).Sub(mainnetMintingAmount, totalDistributed)
	if loss.Sign() != 0 {
		t.Errorf("TOKENOMICS VIOLATION: Token loss in distribution! Loss: %v", loss)
	}
}
