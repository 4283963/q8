package battle

import (
	"fmt"
	"math"
	"math/rand"
)

type Attributes struct {
	Name        string  `json:"name"`
	HP          float64 `json:"hp"`
	ATK         float64 `json:"atk"`
	DEF         float64 `json:"def"`
	SPD         float64 `json:"spd"`
	CRITRate    float64 `json:"crit_rate"`
	CRITDamage  float64 `json:"crit_damage"`
	MissRate    float64 `json:"miss_rate"`
	DodgeRate   float64 `json:"dodge_rate"`
	HpRecover   float64 `json:"hp_recover"`
	ATKInterval float64 `json:"atk_interval"`
}

type Fighter struct {
	Attr      Attributes
	CurHP     float64
	Cooldown  float64
	Dead      bool
}

func NewFighter(a Attributes) *Fighter {
	return &Fighter{Attr: a, CurHP: a.HP, Cooldown: 0.0}
}

func (f *Fighter) String() string {
	return fmt.Sprintf("%s(hp=%.1f/%0.f)", f.Attr.Name, f.CurHP, f.Attr.HP)
}

type DamageResult struct {
	Damage float64
	IsCrit bool
	IsMiss bool
}

type BattleConfig struct {
	MaxRounds int     `json:"max_rounds"`
	RandSeed  int64   `json:"rand_seed,omitempty"`
}

type BattleResult struct {
	Winner        string  `json:"winner"`
	Round         int     `json:"round"`
	Time          float64 `json:"time"`
	AHpRemain     float64 `json:"a_hp_remain"`
	AHpRatio      float64 `json:"a_hp_ratio"`
	BHpRemain     float64 `json:"b_hp_remain"`
	BHpRatio      float64 `json:"b_hp_ratio"`
	ADealt        float64 `json:"a_dealt"`
	BDealt        float64 `json:"b_dealt"`
}

func Damage(atk, def_, critRate, critDamage, missRate, dodgeRate float64, rng *rand.Rand) DamageResult {
	if rng == nil {
		rng = rand.New(rand.NewSource(rand.Int63()))
	}
	if missRate > 0 && rng.Float64() < missRate {
		return DamageResult{IsMiss: true}
	}
	if dodgeRate > 0 && rng.Float64() < dodgeRate {
		return DamageResult{IsMiss: true}
	}
	isCrit := critRate > 0 && rng.Float64() < critRate
	mul := 1.0
	if isCrit {
		mul = critDamage
	}
	reduce := def_ / (def_ + 200.0)
	base := atk * (1.0 - reduce)
	dmg := base * mul
	dmg = dmg * (0.95 + rng.Float64()*0.1)
	if dmg < 1 {
		dmg = 1
	}
	return DamageResult{Damage: dmg, IsCrit: isCrit}
}

func Resolve(a, b *Fighter, cfg BattleConfig, rng *rand.Rand) BattleResult {
	if rng == nil {
		rng = rand.New(rand.NewSource(rand.Int63()))
	}
	maxRounds := cfg.MaxRounds
	if maxRounds <= 0 {
		maxRounds = 99999
	}
	var time float64
	round := 0
	var aDealt, bDealt float64
	aDead := false
	bDead := false
	for round < maxRounds && !aDead && !bDead {
		round++
		nextA := math.Max(0.01, a.Attr.ATKInterval)
		nextB := math.Max(0.01, b.Attr.ATKInterval)
		step := nextA
		if nextB < step {
			step = nextB
		}
		time += step
		a.Cooldown += step
		b.Cooldown += step
		if a.Cooldown >= nextA {
			a.Cooldown = 0
			r := Damage(a.Attr.ATK, b.Attr.DEF, a.Attr.CRITRate, a.Attr.CRITDamage, 0, b.Attr.DodgeRate, rng)
			if !r.IsMiss {
				b.CurHP -= r.Damage
				aDealt += r.Damage
				if b.CurHP <= 0 {
					b.CurHP = 0
					bDead = true
				}
			}
		}
		if !bDead && b.Cooldown >= nextB {
			b.Cooldown = 0
			r := Damage(b.Attr.ATK, a.Attr.DEF, b.Attr.CRITRate, b.Attr.CRITDamage, 0, a.Attr.DodgeRate, rng)
			if !r.IsMiss {
				a.CurHP -= r.Damage
				bDealt += r.Damage
				if a.CurHP <= 0 {
					a.CurHP = 0
					aDead = true
				}
			}
		}
	}
	var winner string
	switch {
	case aDead && bDead:
		winner = "draw"
	case aDead:
		winner = "B"
	case bDead:
		winner = "A"
	default:
		if a.CurHP > b.CurHP {
			winner = "A"
		} else if b.CurHP > a.CurHP {
			winner = "B"
		} else {
			winner = "draw"
		}
	}
	return BattleResult{
		Winner:    winner,
		Round:     round,
		Time:      time,
		AHpRemain: a.CurHP,
		AHpRatio:  a.CurHP / math.Max(a.Attr.HP, 1),
		BHpRemain: b.CurHP,
		BHpRatio:  b.CurHP / math.Max(b.Attr.HP, 1),
		ADealt:    aDealt,
		BDealt:    bDealt,
	}
}
