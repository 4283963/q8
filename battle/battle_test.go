package battle

import (
	"math"
	"math/rand"
	"testing"
)

func TestDamageNoCrit(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	r := Damage(100, 50, 0, 1.5, 0, 0, rng)
	if r.IsCrit {
		t.Error("expected no crit")
	}
	if r.IsMiss {
		t.Error("expected no miss")
	}
	if r.Damage < 1 {
		t.Errorf("expected damage >= 1, got %.2f", r.Damage)
	}
	reduce := 50.0 / (50.0 + 200.0)
	base := 100.0 * (1.0 - reduce)
	expectedMin := base * 0.95
	expectedMax := base * 1.0
	if r.Damage < expectedMin-0.01 || r.Damage > expectedMax+0.01 {
		t.Errorf("expected damage in [%.2f, %.2f], got %.2f", expectedMin, expectedMax, r.Damage)
	}
}

func TestDamageCrit(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	r := Damage(100, 50, 1.0, 2.0, 0, 0, rng)
	if !r.IsCrit {
		t.Error("expected crit")
	}
	if r.Damage < 1 {
		t.Errorf("expected damage >= 1, got %.2f", r.Damage)
	}
}

func TestDamageMiss(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	r := Damage(100, 50, 0, 1.5, 1.0, 0, rng)
	if !r.IsMiss {
		t.Error("expected miss")
	}
	if r.Damage != 0 {
		t.Errorf("expected damage 0, got %.2f", r.Damage)
	}
}

func TestDamageDodge(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	r := Damage(100, 50, 0, 1.5, 0, 1.0, rng)
	if !r.IsMiss {
		t.Error("expected dodge = miss")
	}
}

func TestDamageMinimum(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	r := Damage(1, 9999, 0, 1.5, 0, 0, rng)
	if r.Damage < 1 {
		t.Errorf("expected minimum damage 1, got %.2f", r.Damage)
	}
}

func TestResolveAOneShotsB(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	a := NewFighter(Attributes{Name: "A", HP: 1000, ATK: 9999, DEF: 0, SPD: 100,
		CRITRate: 0, CRITDamage: 1.5, ATKInterval: 1.0})
	b := NewFighter(Attributes{Name: "B", HP: 100, ATK: 1, DEF: 0, SPD: 1,
		CRITRate: 0, CRITDamage: 1.5, ATKInterval: 100.0})
	res := Resolve(a, b, BattleConfig{MaxRounds: 100}, rng)
	if res.Winner != "A" {
		t.Errorf("expected A to win, got %s", res.Winner)
	}
	if res.Round > 2 {
		t.Errorf("expected 1-2 rounds, got %d", res.Round)
	}
}

func TestResolveBOneShotsA(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	a := NewFighter(Attributes{Name: "A", HP: 100, ATK: 1, DEF: 0, SPD: 1,
		CRITRate: 0, CRITDamage: 1.5, ATKInterval: 100.0})
	b := NewFighter(Attributes{Name: "B", HP: 1000, ATK: 9999, DEF: 0, SPD: 100,
		CRITRate: 0, CRITDamage: 1.5, ATKInterval: 1.0})
	res := Resolve(a, b, BattleConfig{MaxRounds: 100}, rng)
	if res.Winner != "B" {
		t.Errorf("expected B to win, got %s", res.Winner)
	}
}

func TestResolveMaxRounds(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	a := NewFighter(Attributes{Name: "A", HP: 10000, ATK: 1, DEF: 9999, SPD: 100,
		CRITRate: 0, CRITDamage: 1.5, ATKInterval: 1.0})
	b := NewFighter(Attributes{Name: "B", HP: 10000, ATK: 1, DEF: 9999, SPD: 100,
		CRITRate: 0, CRITDamage: 1.5, ATKInterval: 1.0})
	res := Resolve(a, b, BattleConfig{MaxRounds: 50}, rng)
	if res.Round != 50 {
		t.Errorf("expected 50 rounds, got %d", res.Round)
	}
	if res.Winner == "" {
		t.Error("expected a winner (hp comparison at max rounds)")
	}
}

func TestResolveHpRemain(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	a := NewFighter(Attributes{Name: "A", HP: 1000, ATK: 100, DEF: 50, SPD: 100,
		CRITRate: 0, CRITDamage: 1.5, ATKInterval: 1.0})
	b := NewFighter(Attributes{Name: "B", HP: 1000, ATK: 100, DEF: 50, SPD: 100,
		CRITRate: 0, CRITDamage: 1.5, ATKInterval: 1.0})
	res := Resolve(a, b, BattleConfig{MaxRounds: 1000}, rng)
	if res.AHpRatio < 0 || res.AHpRatio > 1 {
		t.Errorf("A HP ratio out of range: %.4f", res.AHpRatio)
	}
	if res.BHpRatio < 0 || res.BHpRatio > 1 {
		t.Errorf("B HP ratio out of range: %.4f", res.BHpRatio)
	}
	if res.AHpRemain < 0 || res.AHpRemain > 1000 {
		t.Errorf("A HP out of range: %.2f", res.AHpRemain)
	}
	if res.BHpRemain < 0 || res.BHpRemain > 1000 {
		t.Errorf("B HP out of range: %.2f", res.BHpRemain)
	}
	if res.Time <= 0 {
		t.Errorf("expected positive time, got %.2f", res.Time)
	}
}

func TestResolveNoNegativeDamage(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	a := NewFighter(Attributes{Name: "A", HP: 100, ATK: 1, DEF: 9999, SPD: 100,
		CRITRate: 0, CRITDamage: 1.5, ATKInterval: 1.0})
	b := NewFighter(Attributes{Name: "B", HP: 100, ATK: 1, DEF: 9999, SPD: 100,
		CRITRate: 0, CRITDamage: 1.5, ATKInterval: 1.0})
	res := Resolve(a, b, BattleConfig{MaxRounds: 50}, rng)
	if res.ADealt < 0 || res.BDealt < 0 {
		t.Error("dealt damage cannot be negative")
	}
	if res.AHpRemain < 0 || res.BHpRemain < 0 {
		t.Error("HP cannot be negative")
	}
}

func TestResolveNilRng(t *testing.T) {
	a := NewFighter(Attributes{Name: "A", HP: 100, ATK: 10, DEF: 5, SPD: 100,
		CRITRate: 0.5, CRITDamage: 1.5, ATKInterval: 1.0})
	b := NewFighter(Attributes{Name: "B", HP: 100, ATK: 10, DEF: 5, SPD: 100,
		CRITRate: 0.5, CRITDamage: 1.5, ATKInterval: 1.0})
	res := Resolve(a, b, BattleConfig{MaxRounds: 100}, nil)
	if res.Winner == "" {
		t.Error("expected a winner with nil rng")
	}
}

func TestDamageExtremeDef(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	r := Damage(100, 99999, 0, 1.5, 0, 0, rng)
	if r.Damage < 1 {
		t.Errorf("expected minimum damage 1, got %.2f", r.Damage)
	}
}

func TestResolveCooldown(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	a := NewFighter(Attributes{Name: "A", HP: 100, ATK: 10, DEF: 0, SPD: 100,
		CRITRate: 0, CRITDamage: 1.5, ATKInterval: 2.0})
	b := NewFighter(Attributes{Name: "B", HP: 100, ATK: 10, DEF: 0, SPD: 100,
		CRITRate: 0, CRITDamage: 1.5, ATKInterval: 3.0})
	res := Resolve(a, b, BattleConfig{MaxRounds: 100}, rng)
	if res.Time <= 0 {
		t.Error("expected positive time")
	}
}

func TestDamageDeterministic(t *testing.T) {
	rng1 := rand.New(rand.NewSource(12345))
	rng2 := rand.New(rand.NewSource(12345))
	for i := 0; i < 100; i++ {
		r1 := Damage(100, 50, 0.3, 1.8, 0.1, 0.1, rng1)
		r2 := Damage(100, 50, 0.3, 1.8, 0.1, 0.1, rng2)
		if r1.Damage != r2.Damage || r1.IsCrit != r2.IsCrit || r1.IsMiss != r2.IsMiss {
			t.Errorf("round %d: not deterministic (%+v vs %+v)", i, r1, r2)
		}
	}
}

func TestResolveDeterministic(t *testing.T) {
	seed := int64(99999)
	run := func() BattleResult {
		rng := rand.New(rand.NewSource(seed))
		a := NewFighter(Attributes{Name: "A", HP: 500, ATK: 30, DEF: 15, SPD: 100,
			CRITRate: 0.2, CRITDamage: 1.7, ATKInterval: 1.2})
		b := NewFighter(Attributes{Name: "B", HP: 500, ATK: 30, DEF: 15, SPD: 100,
			CRITRate: 0.2, CRITDamage: 1.7, ATKInterval: 1.2})
		return Resolve(a, b, BattleConfig{MaxRounds: 1000}, rng)
	}
	r1 := run()
	r2 := run()
	if r1.Winner != r2.Winner || r1.Round != r2.Round ||
		math.Abs(r1.Time-r2.Time) > 0.001 || r1.AHpRemain != r2.AHpRemain {
		t.Errorf("not deterministic: %+v vs %+v", r1, r2)
	}
}
