package public

import "maple/combat"

// Each item card supplies its fully reinforced panel.
func reinforcementLevel(gear combat.Gear) int {
	var highest int
	for level := range gear.Levels {
		highest = max(highest, level)
	}
	return highest
}

func ApplyMainPanel(stats *combat.Stats, gear combat.Gear, build combat.GearBuild) {
	p := gear.Levels[reinforcementLevel(gear)]
	factor := QualityFactor(build.Quality)
	stats.HPFlat += p.HP * factor
	stats.DefenseFlat += p.Defense * factor
	stats.BreakPower += p.BreakPower * factor
	stats.HealingBonus += p.HealingBonus * factor
	stats.AttackBonus += p.AttackBonus * factor
	stats.AttackFlat += p.AttackFlat * factor
	stats.HPBonus += p.HPBonus * factor
	stats.DefenseBonus += p.DefenseBonus * factor
	stats.Overlimit += p.Overlimit * factor
	stats.OverlimitCritRate += p.OverlimitCritRate * factor
	stats.CritRate += p.CritRate * factor
	stats.CritDamage += p.CritDamage * factor
	stats.CooldownReduction += p.CooldownReduction * factor
	stats.EnergyRecharge += p.EnergyRecharge * factor
}
