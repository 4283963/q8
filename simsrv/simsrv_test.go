package simsrv

import (
	"testing"

	"sandbox/battle"
)

func TestRunBasic(t *testing.T) {
	req := BatchRequest{
		A: battle.Attributes{
			Name: "A", HP: 1000, ATK: 100, DEF: 50, SPD: 100,
			CRITRate: 0.2, CRITDamage: 1.8, ATKInterval: 1.0,
		},
		B: battle.Attributes{
			Name: "B", HP: 1000, ATK: 100, DEF: 50, SPD: 100,
			CRITRate: 0.2, CRITDamage: 1.8, ATKInterval: 1.0,
		},
		Config:      battle.BattleConfig{MaxRounds: 500},
		Iterations:  10000,
		Concurrency: 4,
		HPBucket:    10,
		TimeBucket:  0.5,
	}

	result := Run(req)

	if result.Total != 10000 {
		t.Errorf("expected total 10000, got %d", result.Total)
	}
	if result.AWins+result.BWins+result.Draws != 10000 {
		t.Errorf("wins + draws != total: %d + %d + %d = %d",
			result.AWins, result.BWins, result.Draws, result.AWins+result.BWins+result.Draws)
	}
	if result.AWinsRate+result.BWinsRate+result.DrawsRate < 0.999 ||
		result.AWinsRate+result.BWinsRate+result.DrawsRate > 1.001 {
		t.Errorf("rates don't sum to 1: %.4f + %.4f + %.4f = %.4f",
			result.AWinsRate, result.BWinsRate, result.DrawsRate,
			result.AWinsRate+result.BWinsRate+result.DrawsRate)
	}
	if len(result.AHPHist) != 10 {
		t.Errorf("expected 10 HP buckets for A, got %d", len(result.AHPHist))
	}
	if len(result.BHPHist) != 10 {
		t.Errorf("expected 10 HP buckets for B, got %d", len(result.BHPHist))
	}
	totalHistA := 0
	for _, v := range result.AHPHist {
		totalHistA += v
	}
	if totalHistA != 10000 {
		t.Errorf("A HP hist sum != total: %d vs %d", totalHistA, 10000)
	}
	totalHistB := 0
	for _, v := range result.BHPHist {
		totalHistB += v
	}
	if totalHistB != 10000 {
		t.Errorf("B HP hist sum != total: %d vs %d", totalHistB, 10000)
	}
	if result.DurationMs <= 0 {
		t.Errorf("expected positive duration, got %d", result.DurationMs)
	}
}

func TestRunAsymmetric(t *testing.T) {
	req := BatchRequest{
		A: battle.Attributes{
			Name: "Strong", HP: 2000, ATK: 150, DEF: 100, SPD: 120,
			CRITRate: 0.3, CRITDamage: 2.0, ATKInterval: 0.8,
		},
		B: battle.Attributes{
			Name: "Weak", HP: 800, ATK: 50, DEF: 30, SPD: 80,
			CRITRate: 0.1, CRITDamage: 1.5, ATKInterval: 1.5,
		},
		Config:      battle.BattleConfig{MaxRounds: 500},
		Iterations:  5000,
		Concurrency: 2,
		HPBucket:    10,
		TimeBucket:  1.0,
	}

	result := Run(req)

	if result.AWinsRate <= result.BWinsRate {
		t.Errorf("expected A (strong) to have higher win rate than B (weak): A=%.2f%% B=%.2f%%",
			result.AWinsRate*100, result.BWinsRate*100)
	}
}

func TestRunConcurrencySafety(t *testing.T) {
	for iter := 0; iter < 5; iter++ {
		req := BatchRequest{
			A: battle.Attributes{
				Name: "A", HP: 500, ATK: 50, DEF: 25, SPD: 100,
				CRITRate: 0.2, CRITDamage: 1.8, ATKInterval: 1.0,
			},
			B: battle.Attributes{
				Name: "B", HP: 500, ATK: 50, DEF: 25, SPD: 100,
				CRITRate: 0.2, CRITDamage: 1.8, ATKInterval: 1.0,
			},
			Config:      battle.BattleConfig{MaxRounds: 500},
			Iterations:  5000,
			Concurrency: 8,
			HPBucket:    10,
			TimeBucket:  0.5,
		}

		result := Run(req)

		if result.AWins+result.BWins+result.Draws != result.Total {
			t.Errorf("iter %d: wins+draws (%d) != total (%d)",
				iter, result.AWins+result.BWins+result.Draws, result.Total)
		}

		totalHistA := 0
		for _, v := range result.AHPHist {
			totalHistA += v
		}
		if totalHistA != result.Total {
			t.Errorf("iter %d: A HP hist sum (%d) != total (%d)", iter, totalHistA, result.Total)
		}
	}
}

func TestRunDefaults(t *testing.T) {
	req := BatchRequest{
		A: battle.Attributes{Name: "A", HP: 100, ATK: 10, DEF: 5, ATKInterval: 1.0},
		B: battle.Attributes{Name: "B", HP: 100, ATK: 10, DEF: 5, ATKInterval: 1.0},
	}
	result := Run(req)

	if result.Total != 100000 {
		t.Errorf("expected default 100000 iterations, got %d", result.Total)
	}
	if len(result.AHPHist) != 10 {
		t.Errorf("expected default 10 HP buckets, got %d", len(result.AHPHist))
	}
}
