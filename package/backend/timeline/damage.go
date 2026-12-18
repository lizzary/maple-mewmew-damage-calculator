package timeline

import (
	"fmt"
	"maple/characters/dummy"
	"maple/combat"
	"math"
)

// hitPanel is also the source of the replay's unfiltered main-element panel.
func (a *actor) hitPanel(h combat.Hit, action combat.Action) Panel {
	p, _ := a.attackPanel(h, action)
	return p
}

func (a *actor) BaseAttack() float64 {
	_, attack := a.attackPanel(combat.Hit{Element: a.def.Element}, "")
	return attack
}

func (a *actor) Attack() float64 {
	return a.hitPanel(combat.Hit{Element: a.def.Element}, a.resolvingAction).Attack
}

// Attribute conversions sample the same loadout as damage, before battle buffs.
func (a *actor) attackPanel(h combat.Hit, action combat.Action) (Panel, float64) {
	thunder := float64(a.Marks("thunder"))
	p := Panel{
		BaseAttack:        a.stats.Attack,
		CritRate:          a.stats.CritRate + 0.002*thunder,
		CritDamage:        a.stats.CritDamage + 0.004*thunder,
		OverlimitCritRate: a.stats.OverlimitCritRate + 0.002*float64(a.Marks("wood")),
		DamageBonus:       0.004*float64(a.Marks("water")) + h.Bonus,
		ElementalBonus:    0.004 * float64(a.Marks("dark")),
		Penetration:       0.003 * float64(a.Marks("ice")),
	}
	loadoutRate, loadoutFlat := a.stats.AttackBonus, a.stats.AttackFlat
	attackRate := 0.005 * float64(a.Marks("fire"))
	var attackFlat, strengthRate, strengthFlat float64
	broken := a.result.Target.Broken
	for _, e := range a.buffs {
		if !e.affects(a, h.Kibo) || (e.Element != "" && e.Element != h.Element) ||
			(e.Action != "" && (e.Action != action || h.True || h.Overlimit)) {
			continue
		}
		if e.Loadout {
			loadoutRate += e.Attack
			loadoutFlat += e.AttackFlat
		} else {
			if e.Target != "enemy" {
				attackRate += e.Attack
				attackFlat += e.AttackFlat
			}
			strengthFlat += e.OverlimitFlat
		}
		strengthRate += e.Overlimit
		p.CritRate += e.CritRate
		p.CritDamage += e.CritDamage
		p.Penetration += e.DefensePenetration
		p.DefenseReduction += e.DefenseReduction
		p.OverlimitCritRate += e.OverlimitCritRate
		p.ElementalBonus += e.ElementalDamage + e.ElementalVulnerability
		// Element-specific vulnerability reduces resistance, not general mitigation.
		if e.Element != "" {
			p.ElementalBonus += e.Damage + e.Vulnerability
		} else {
			p.DamageBonus += e.Damage
			p.Vulnerability += e.Vulnerability
		}
		if broken {
			p.DamageBonus += e.BrokenDamage
			p.Vulnerability += e.BrokenVulnerability
		}
		if h.Overlimit {
			p.DamageBonus += e.OverlimitDamage + e.FinalOverlimitDamage
		} else if action == combat.Heavy && !h.True {
			p.DamageBonus += e.HeavyDamage
		}
	}
	loadoutAttack := p.BaseAttack*(1+loadoutRate) + loadoutFlat
	p.Attack = loadoutAttack*(1+attackRate) + attackFlat
	p.Overlimit = a.BaseOverlimit()*(1+strengthRate) + strengthFlat
	return p, loadoutAttack
}

func (a *actor) Hit(h combat.Hit) {
	if h.Element == "" {
		h.Element = a.def.Element
	}
	sig := combat.Signal{
		Kind: combat.BeforeHit, Slot: a.slot, Action: a.resolvingAction, Name: h.Name,
		Element: h.Element, Overlimit: h.Overlimit, SecondaryOverlimit: h.SecondaryOverlimit,
		True: h.True, Kibo: h.Kibo, TargetBroken: a.result.Target.Broken,
		Damage: a.stats.Attack*max(0, h.Ratio) + h.Flat,
	}
	if sig.Damage > 0 {
		a.broadcast(sig)
	}
	p := a.hitPanel(h, a.resolvingAction)
	target := a.TargetState()
	damage := (p.Attack*max(0, h.Ratio) + h.Flat) * a.result.Target.DamageMultiplier()
	if !h.Overlimit {
		damage *= 1 + p.Overlimit/4000
		if target.Broken {
			damage *= 1 + 0.10*float64(a.pursuitStacks)
		}
	}
	var critChance float64
	if !h.True {
		g := 500 + 5*float64(a.build.Level)
		defense := target.Defense * max(0, 1-p.DefenseReduction) * max(0, 1-p.Penetration)
		damage *= g / (g + defense) * max(0, 1+p.ElementalBonus) * max(0, 1+p.DamageBonus+p.Vulnerability)
		if h.Overlimit {
			damage *= max(1, 1+p.Overlimit/100) * (1 + min(1, max(0, p.OverlimitCritRate)))
		} else {
			critChance = min(1, max(0, p.CritRate))
			damage *= 1 + critChance*(p.CritDamage-1)
		}
	}
	damage = max(0, damage)
	a.damage += damage
	a.result.TotalDamage += damage
	a.result.Events = append(a.result.Events, Event{TimeMS: a.now, Kind: "hit", Slot: a.slot, Name: h.Name, Damage: damage,
		Element: h.Element, Overlimit: h.Overlimit, True: h.True, Kibo: h.Kibo})
	toughness := 0.0
	if h.Toughness > 0 && !h.True {
		action := a.resolvingAction
		if h.Overlimit {
			action = ""
		}
		toughness = roundToughness(h.Toughness * a.toughnessFactor(h.Kibo, h.Element, action))
	}
	if !h.Kibo && !h.True && !h.Overlimit {
		a.recoverOnHit(a.autoResource.EnergyGain)
		toughness += a.resourceToughness(a.autoResource)
		a.autoResource = combat.Resource{}
	}
	a.takeDamage(damage, toughness)
	sig.Kind, sig.Damage, sig.CritChance, sig.TargetBroken = "hit", damage, critChance, target.Broken
	a.broadcast(sig)
	if !h.True && !h.Overlimit {
		a.onMarkHit()
	}
}

// The target's general absorption (202) and elemental absorption (205–214)
// multiply independently. The source's efficiency (222) depends on skill tags.
func (a *actor) toughnessBonuses(kibo bool, element string, action combat.Action) (efficiency, taken, elemental float64) {
	efficiency = 0.006 * float64(a.Marks("earth"))
	for _, e := range a.buffs {
		if !e.affects(a, kibo) || e.Action != "" && e.Action != action || e.Element != "" && e.Element != element {
			continue
		}
		efficiency += e.BreakEfficiency
		if e.Element == "" {
			taken += e.BreakTaken
		} else {
			elemental += e.BreakTaken
		}
	}
	return
}

func (a *actor) toughnessFactor(kibo bool, element string, action combat.Action) float64 {
	efficiency, taken, elemental := a.toughnessBonuses(kibo, element, action)
	return max(0, 1+efficiency) * max(0, 1+taken) * max(0, 1+elemental)
}

// Match template_levelpressure.break_levelpressure for the supported level gaps.
func (a *actor) scaledBreakPower() float64 {
	gap := max(0, a.result.Target.Level-a.build.Level)
	scale := float64(float32(math.Pow(.96, float64(gap))))
	return (max(0, a.def.BreakPower) + a.stats.BreakPower) * scale
}

// Round each contact, including exact half points, at game precision.
func roundToughness(points float64) float64 {
	return math.RoundToEven(float64(float32(points)))
}

func (a *actor) takeDamage(amount, toughness float64) {
	target := a.result.Target
	hpReset, breakStarted := target.Take(amount, toughness)
	if hpReset {
		a.event("hpReset", "木桩生命回满", 0)
	}
	if !breakStarted {
		return
	}
	a.toughnessEvent(combat.ToughnessBreak, "木桩破韧", dummy.BreakDurationMS)
	// Both transitions precede ordinary ticks and actions at the same millisecond.
	a.schedule(combat.EffectClock, dummy.BreakDurationMS, expiry, func() {
		target.Broken = false
		a.toughnessEvent(combat.ToughnessBreakEnd, "木桩起身", dummy.RecoveryMS)
	})
	a.schedule(combat.EffectClock, dummy.BreakDurationMS+dummy.RecoveryMS, expiry, func() {
		target.Toughness = target.MaxToughness
		a.pursuitStacks = 0
		a.toughnessEvent(combat.ToughnessReset, "木桩韧性回满", 0)
	})
}

func (a *actor) toughnessEvent(kind, name string, durationMS int) {
	a.result.Events = append(a.result.Events, Event{TimeMS: a.now, Kind: kind, Slot: a.slot,
		Name: name, Target: "enemy", DurationMS: durationMS})
	a.broadcast(combat.Signal{Kind: kind, Slot: a.slot})
}

func (a *actor) resource(key string) combat.Resource {
	r, ok := a.def.Resources[key]
	if !ok {
		return combat.Resource{}
	}
	if !a.warned[key] && (r.EnergyGain == combat.Missing || r.ToughnessRatio == combat.Missing || a.def.BreakPower == combat.Missing && r.ToughnessRatio > 0) {
		a.result.Warnings = append(a.result.Warnings, fmt.Sprintf("%s 的 %s 回能或削韧资料不全，缺失项按 0 计算", a.def.Name, key))
		a.warned[key] = true
	}
	return r
}

func (a *actor) ApplyResource(key string) {
	r := a.resource(key)
	a.recoverOnHit(r.EnergyGain)
	if points := a.resourceToughness(r); points > 0 {
		a.takeDamage(0, points)
	}
}

func (a *actor) resourceToughness(r combat.Resource) float64 {
	if r.ToughnessRatio <= 0 || a.result.Target.Toughness == 0 {
		return 0
	}
	element := r.Element
	if element == "" {
		element = a.def.Element
	}
	action := a.resolvingAction
	if r.Untagged {
		action = ""
	} else if r.Action != "" {
		action = r.Action
	}
	power := a.scaledBreakPower() * a.toughnessFactor(false, element, action)
	hits := float64(max(1, r.Hits))
	return hits * roundToughness(power*r.ToughnessRatio/hits)
}
