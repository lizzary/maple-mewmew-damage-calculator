package timeline

import (
	"fmt"
	"maple/combat"
	"math"
)

func (a *actor) Hit(h combat.Hit) {
	element := h.Element
	if element == "" {
		element = a.def.Element
	}
	attack := a.stats.AttackBonus + 0.005*float64(a.Marks("fire"))
	flatAttack := a.stats.AttackFlat
	elemental := 0.004 * float64(a.Marks("dark"))
	general := 0.004 * float64(a.Marks("water"))
	penetration := 0.003 * float64(a.Marks("ice"))
	thunder := float64(a.Marks("thunder"))
	critRate := a.stats.CritRate + 0.002*thunder
	critDamage := a.stats.CritDamage + 0.004*thunder
	broken := a.TargetState().Broken
	overlimitCrit := a.stats.OverlimitCritRate
	var vulnerable, defenseReduction, finalOverlimit float64
	for _, e := range a.buffs {
		if !e.applies(a) || (e.KiboOnly && !h.Kibo) || (e.Element != "" && e.Element != element) ||
			(e.Action != "" && (e.Action != a.resolvingAction || h.True || h.Overlimit)) {
			continue
		}
		attack += e.Attack
		flatAttack += e.AttackFlat
		if a.resolvingAction == combat.Heavy && !h.Overlimit && !h.True {
			general += e.HeavyDamage
		}
		critRate += e.CritRate
		critDamage += e.CritDamage
		penetration += e.DefensePenetration
		defenseReduction += e.DefenseReduction
		elemental += e.ElementalDamage
		vulnerable += e.Vulnerability
		if broken {
			vulnerable += e.BrokenVulnerability
		}
		overlimitCrit += e.OverlimitCritRate
		if h.Overlimit {
			general += e.OverlimitDamage
			finalOverlimit += e.FinalOverlimitDamage
		}
		if e.Element == "" {
			general += e.Damage
		} else {
			elemental += e.Damage
		}
	}
	brokenMultiplier := a.result.Target.DamageMultiplier()
	if broken && !h.Overlimit {
		brokenMultiplier += 0.10 * float64(a.pursuitStacks)
	}
	damage := ((a.stats.Attack*(1+attack)+flatAttack)*max(0, h.Ratio) + h.Flat) * brokenMultiplier
	var critChance float64
	if !h.True {
		g := 500 + 5*float64(a.build.Level)
		strength := a.overlimit()
		defense := a.result.Target.Defense * max(0, 1-defenseReduction) * max(0, 1-penetration)
		damage *= g / (g + defense) * (1 + elemental) * (1 + general + h.Bonus) * (1 + vulnerable) * (1 + strength/4000)
		if h.Overlimit {
			// Overlimit crits deal double damage. Wood marks add 0.2% chance per stack.
			chance := min(1, max(0, overlimitCrit+0.002*float64(a.Marks("wood"))))
			damage *= (1 + strength/100) * (1 + chance) * (1 + finalOverlimit)
		} else {
			critChance = min(1, max(0, critRate))
			damage *= 1 + critChance*(critDamage-1)
		}
	}
	damage = max(0, damage)
	a.damage += damage
	a.result.TotalDamage += damage
	a.applyDamage(damage, h.Toughness, h.Kibo)
	a.result.Events = append(a.result.Events, Event{TimeMS: a.now, Kind: "hit", Slot: a.slot, Name: h.Name, Damage: damage,
		Element: element, Overlimit: h.Overlimit, True: h.True, Kibo: h.Kibo})
	a.broadcast(combat.Signal{Kind: "hit", Slot: a.slot, Action: a.resolvingAction, Name: h.Name, Damage: damage, CritChance: critChance, Element: element, Overlimit: h.Overlimit})
	if !h.True && !h.Overlimit {
		a.onMarkHit()
	}
}
func (a *actor) applyDamage(amount, toughness float64, kibo bool) {
	if toughness > 0 {
		efficiency := 0.006 * float64(a.Marks("earth"))
		var taken float64
		for _, e := range a.buffs {
			if e.applies(a) && (!e.KiboOnly || kibo) && (e.Action == "" || e.Action == a.resolvingAction) {
				efficiency += e.BreakEfficiency
				taken += e.BreakTaken
			}
		}
		toughness *= (1 + efficiency) * (1 + taken)
	}
	hpReset, toughnessReset := a.result.Target.Take(amount, toughness)
	if hpReset {
		a.event("hpReset", "木桩生命回满", 0)
	}
	if toughnessReset {
		a.pursuitStacks = 0
		a.event("toughnessReset", "木桩韧性回满", 0)
		a.broadcast(combat.Signal{Kind: "toughnessReset", Slot: a.slot})
	}
}
func (a *actor) ApplyResource(key string) {
	r, ok := a.def.Resources[key]
	if !ok {
		return
	}
	if !a.warned[key] && (r.EnergyGain == combat.Missing || r.ToughnessRatio == combat.Missing || a.def.BreakPower == combat.Missing && r.ToughnessRatio > 0) {
		a.result.Warnings = append(a.result.Warnings, fmt.Sprintf("%s 的 %s 回能或削韧资料不全，缺失项按 0 计算", a.def.Name, key))
		a.warned[key] = true
	}
	a.gainEnergy(max(0, r.EnergyGain))
	breakPower := max(0, a.def.BreakPower) + a.stats.BreakPower
	if r.ToughnessRatio > 0 && breakPower > 0 {
		scale := math.Pow(0.96, float64(max(0, a.result.Target.Level-a.build.Level)))
		a.applyDamage(0, breakPower*r.ToughnessRatio*scale, false)
	}
}
