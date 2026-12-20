package combat

import "fmt"

// KiboPotential grades are independent. An omitted dimension means SSS.
type KiboPotential struct {
	HP         string `json:"hp,omitempty"`
	Attack     string `json:"attack,omitempty"`
	Defense    string `json:"defense,omitempty"`
	BreakPower string `json:"breakPower,omitempty"`
	Overlimit  string `json:"overlimit,omitempty"`
	CritRate   string `json:"critRate,omitempty"`
}

type KiboPotentialTier struct {
	Grade      string  `json:"grade"`
	Multiplier float64 `json:"multiplier"` // all dimensions except critical chance
	CritRate   float64 `json:"critRate"`   // additive chance
}

// pet_talent_upgrade, ordinary combat. Duel potential uses a different table.
var KiboPotentialTiers = []KiboPotentialTier{
	{"F", 0.8, 0},
	{"E", 0.9, 0.005},
	{"D", 1, 0.01},
	{"C", 1.1, 0.02},
	{"B", 1.2, 0.04},
	{"A", 1.3, 0.08},
	{"S", 1.4, 0.12},
	{"SS", 1.5, 0.14},
	{"SSS", 1.65, 0.182},
}

func potentialTier(grade string) KiboPotentialTier {
	if grade == "" {
		return KiboPotentialTiers[len(KiboPotentialTiers)-1]
	}
	for _, tier := range KiboPotentialTiers {
		if tier.Grade == grade {
			return tier
		}
	}
	return KiboPotentialTier{}
}

func (p KiboPotential) Validate() error {
	for _, field := range [...]struct{ name, grade string }{
		{"生命", p.HP}, {"攻击", p.Attack}, {"防御", p.Defense},
		{"破韧值", p.BreakPower}, {"超限强度", p.Overlimit}, {"暴击率", p.CritRate},
	} {
		if potentialTier(field.grade).Grade == "" {
			return fmt.Errorf("奇波%s潜能 %q 无效，应为 F 至 SSS", field.name, field.grade)
		}
	}
	return nil
}

// KiboLevels multiplies the species coefficients by the shared template_value
// progression. Critical chance and damage are constant across levels.
func KiboLevels(species Stats) map[int]Stats {
	growth := [...]struct {
		level                          int
		hp, attack, defense, overlimit float64
	}{
		{1, 1607, 20, 34, 45},
		{10, 2282, 38, 49, 78},
		{20, 3033, 68, 65, 115},
		{30, 3784, 108, 81, 153},
		{40, 4534, 171, 97, 190},
		{50, 5285, 232, 113, 227},
		{60, 6036, 292, 129, 264},
		{70, 6787, 353, 146, 301},
		{80, 7537, 421, 162, 338},
		{90, 8288, 489, 178, 375},
		{100, 9039, 550, 194, 412},
	}
	levels := make(map[int]Stats, len(growth))
	for _, row := range growth {
		s := species
		s.HP *= row.hp
		s.Attack *= row.attack
		s.Defense *= row.defense
		s.Overlimit *= row.overlimit
		s.BreakPower *= 160
		levels[row.level] = s
	}
	return levels
}

// Apply follows the client preview: the level template and the result of
// applying potential are each stored as a float, with double intermediates.
func (p KiboPotential) Apply(s Stats) Stats {
	scale := func(value float64, grade string) float64 {
		template := float64(float32(value))
		return float64(float32(template * potentialTier(grade).Multiplier))
	}
	s.HP = scale(s.HP, p.HP)
	s.Attack = scale(s.Attack, p.Attack)
	s.Defense = scale(s.Defense, p.Defense)
	s.BreakPower = scale(s.BreakPower, p.BreakPower)
	s.Overlimit = scale(s.Overlimit, p.Overlimit)
	s.CritRate += potentialTier(p.CritRate).CritRate
	return s
}

// KiboStats reads a validated build. Each source row is cumulative at the
// beginning of that stage, independent of any explicit skill level override.
func (g Gear) KiboStats(b GearBuild) Stats {
	s := b.Potential.Apply(g.Levels[b.EffectiveLevel()])
	if b.SourceLevel > 0 && b.SourceLevel < len(g.SourceBonuses) {
		bonus := g.SourceBonuses[b.SourceLevel]
		s.HPFlat += bonus.HPFlat
		s.AttackFlat += bonus.AttackFlat
		s.DefenseFlat += bonus.DefenseFlat
		s.BreakPower += bonus.BreakPower
		s.Overlimit += bonus.Overlimit
		s.CritRate += bonus.CritRate
		s.OverlimitCritRate += bonus.OverlimitCritRate
	}
	return s
}
