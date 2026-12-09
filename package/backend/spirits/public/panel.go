// Package public contains panel logic shared by spirit cards.
package public

import (
	"fmt"
	"maple/combat"
)

// ApplyPanel adds the fixed level stats regardless of the owner's profession.
func ApplyPanel(stats *combat.Stats, def combat.Gear, level int) []string {
	panel := def.Levels[level]
	var warnings []string
	add := func(name string, stat *float64, amount float64) {
		if amount == combat.Missing {
			warnings = append(warnings, fmt.Sprintf("%s 等级 %d 缺少 %s，加成按 0 计算", def.Name, level, name))
			return
		}
		*stat += amount
	}
	add("hp", &stats.HP, panel.HP)
	add("hpBonus", &stats.HPBonus, panel.HPBonus)
	add("attack", &stats.Attack, panel.Attack)
	add("attackBonus", &stats.AttackBonus, panel.AttackBonus)
	add("breakPower", &stats.BreakPower, panel.BreakPower)
	add("defense", &stats.Defense, panel.Defense)
	add("defenseBonus", &stats.DefenseBonus, panel.DefenseBonus)
	add("overlimit", &stats.Overlimit, panel.Overlimit)
	add("critRate", &stats.CritRate, panel.CritRate)
	add("critDamage", &stats.CritDamage, panel.CritDamage)
	return warnings
}
