// Package dummy models the stationary target independently of the playable team.
package dummy

import (
	"fmt"
	"maple/combat"
)

const (
	Finite       = "finite"
	Infinite     = "infinite"
	Broken       = "broken"
	infinitePool = 999999999
)

type Config struct {
	Boss          bool   `json:"boss,omitempty"`
	Level         int    `json:"level"`
	HPMode        string `json:"hpMode"`
	ToughnessMode string `json:"toughnessMode"`
}

type Dummy struct {
	Config
	combat.Stats
	MaxHP        float64 `json:"maxHp"`
	Toughness    float64 `json:"toughness"`
	MaxToughness float64 `json:"maxToughness"`
}

func New(config Config) (*Dummy, error) {
	if config.Level == 0 {
		config.Level = 85
	}
	if config.Level < 1 || config.Level > 100 {
		return nil, fmt.Errorf("木桩等级应为 1 至 100")
	}
	if config.HPMode == "" {
		config.HPMode = Finite
	}
	if config.ToughnessMode == "" {
		config.ToughnessMode = Finite
	}
	stats, toughness := panel(config.Level)
	d := &Dummy{Config: config, Stats: stats, MaxHP: stats.HP, MaxToughness: toughness}
	switch config.HPMode {
	case Finite:
	case Infinite:
		d.MaxHP = infinitePool
	default:
		return nil, fmt.Errorf("无效木桩生命模式 %q", config.HPMode)
	}
	switch config.ToughnessMode {
	case Finite:
	case Infinite:
		d.MaxToughness = infinitePool
	case Broken:
		d.MaxToughness = 0
	default:
		return nil, fmt.Errorf("无效木桩韧性模式 %q", config.ToughnessMode)
	}
	d.HP, d.Toughness = d.MaxHP, d.MaxToughness
	return d, nil
}

// Plan satisfies the character-card interface. The training dummy takes no actions.
func (*Dummy) Plan(combat.Context, combat.Action) (combat.Plan, error) { return combat.Plan{}, nil }

func (d *Dummy) DamageMultiplier() float64 {
	if d.ToughnessMode == Broken {
		return 1.5
	}
	return 1
}

// Take receives final damage. A hit that empties a finite pool restores it to
// full immediately, discarding overflow from that hit.
func (d *Dummy) Take(damage, toughness float64) (hpReset, toughnessReset bool) {
	d.HP = max(0, d.HP-max(0, damage))
	if d.HP == 0 && d.HPMode == Finite {
		d.HP = d.MaxHP
		hpReset = true
	}
	d.Toughness = max(0, d.Toughness-max(0, toughness))
	if d.Toughness == 0 && d.ToughnessMode == Finite {
		d.Toughness = d.MaxToughness
		toughnessReset = true
	}
	return
}
