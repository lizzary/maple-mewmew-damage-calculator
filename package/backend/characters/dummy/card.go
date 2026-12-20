// Package dummy models the stationary target independently of the playable team.
package dummy

import (
	"fmt"
	"maple/combat"
	"math"
)

const (
	Finite       = "finite"
	Infinite     = "infinite"
	Broken       = "broken"
	infinitePool = 999999999
)

type Config struct {
	Boss          bool    `json:"boss,omitempty"`
	Level         int     `json:"level"`
	HPMode        string  `json:"hpMode"`
	ToughnessMode string  `json:"toughnessMode"`
	Custom        *Custom `json:"custom,omitempty"`
}

// Custom replaces values of the level table, each only when given. The level still
// sets the level gap for toughness. HP and toughness size the finite pools; the
// infinite and broken modes keep their own.
type Custom struct {
	HP        *float64 `json:"hp,omitempty"`
	Defense   *float64 `json:"defense,omitempty"`
	Toughness *float64 `json:"toughness,omitempty"`
}

// apply checks the given values and puts them in place of the level table's.
func (c *Custom) apply(stats *combat.Stats, toughness *float64) error {
	if c == nil {
		return nil
	}
	for _, field := range []struct {
		value *float64
		into  *float64
		name  string
		min   float64
	}{{c.HP, &stats.HP, "生命", 1}, {c.Defense, &stats.Defense, "防御", 0}, {c.Toughness, toughness, "韧性", 1}} {
		if field.value == nil {
			continue
		}
		v := *field.value
		if math.IsNaN(v) || v < field.min || v > infinitePool {
			return fmt.Errorf("自定义木桩%s应为 %g 至 %d", field.name, field.min, infinitePool)
		}
		*field.into = v
	}
	return nil
}

type Dummy struct {
	Config
	combat.Stats
	MaxHP        float64 `json:"maxHp"`
	Toughness    float64 `json:"toughness"`
	MaxToughness float64 `json:"maxToughness"`
	Broken       bool    `json:"broken"` // current vulnerability, independent of the configured mode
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
	if err := config.Custom.apply(&stats, &toughness); err != nil {
		return nil, err
	}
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
		d.Broken = true
	default:
		return nil, fmt.Errorf("无效木桩韧性模式 %q", config.ToughnessMode)
	}
	d.HP, d.Toughness = d.MaxHP, d.MaxToughness
	return d, nil
}

// Plan satisfies the character-card interface. The training dummy takes no actions.
func (*Dummy) Plan(combat.Context, combat.Action) (combat.Plan, error) { return combat.Plan{}, nil }

func (d *Dummy) DamageMultiplier() float64 {
	if d.Broken {
		return 1.5
	}
	return 1
}

// InJointStrikeRange uses the live finite pool, including a custom maximum.
// The training target always uses the boss gauge, even without the Boss trait.
func (d *Dummy) InJointStrikeRange() bool {
	return d.ToughnessMode == Finite && !d.Broken && d.HP > 0 &&
		d.Toughness > 0 && d.Toughness*10000 <= d.MaxToughness*JointStrikeThreshold
}

// Take refills finite HP immediately. Only the hit that empties finite
// toughness starts a break. Further hits cannot restart it during recovery.
func (d *Dummy) Take(damage, toughness float64) (hpReset, breakStarted bool) {
	d.HP = max(0, d.HP-max(0, damage))
	if d.HP == 0 && d.HPMode == Finite {
		d.HP = d.MaxHP
		hpReset = true
	}
	if d.Toughness > 0 && toughness > 0 {
		d.Toughness = max(0, d.Toughness-toughness)
		if d.Toughness == 0 && d.ToughnessMode == Finite {
			d.Broken = true
			breakStarted = true
		}
	}
	return
}
