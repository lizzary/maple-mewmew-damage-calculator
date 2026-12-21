package public

import (
	"maple/combat"
	"sort"
)

// The two columns follow the order in the game's affix description.
type affixValue struct{ first, second float64 }

type namedAffix struct {
	name  string
	level int
	affixValue
}

type affixes struct {
	effects    []namedAffix
	critStacks combat.CritStacks
}

// ApplyAffixes resolves same-name contributions across the wearer's weapon and armor.
func ApplyAffixes(stats *combat.Stats, build []combat.GearBuild, catalog map[string]combat.Gear) combat.Attachment {
	levels := map[string]int{}
	for _, item := range build {
		for name, progression := range catalog[item.ID].ItemAffixes {
			if level := progression[item.Stars]; level > 0 {
				levels[name] += level
			}
		}
	}
	names := make([]string, 0, len(levels))
	for name := range levels {
		names = append(names, name)
	}
	sort.Strings(names) // reproducible equip events and floating-point summation
	a := &affixes{}
	for _, name := range names {
		curve := affixCurves[name]
		level := min(levels[name], len(curve))
		v := curve[level-1]
		effect := namedAffix{name, level, v}
		switch name {
		case "生息":
			stats.HPFlat += v.first
		case "丰体":
			stats.HPBonus += v.first
		case "壁立":
			stats.DefenseFlat += v.first
		case "坚守":
			stats.DefenseBonus += v.first
		case "猛击":
			stats.AttackBonus += v.first
		case "超限强度":
			stats.Overlimit += v.first
			if level >= 10 {
				a.effects = append(a.effects, effect)
			}
		case "劲贯":
			stats.CritRate += v.first
		case "劲贯伤害":
			stats.CritDamage += v.first
		case "锐守":
			stats.DefenseFlat += v.first
			stats.CritDamage += v.second
		case "殊死":
			stats.DefenseBonus -= v.first
			stats.CritRate += v.second
		case "雄发":
			stats.HPBonus += v.first
			stats.AttackBonus += v.second
		case "凶蚀":
			stats.HPBonus -= v.first
			a.effects = append(a.effects, effect)
		case "聚能":
			stats.EnergyRecharge += v.first
		case "疾转":
			stats.CooldownReduction += v.first
		case "绝地":
			// A passive training dummy never gives the wearer a perfect dodge.
		default:
			a.effects = append(a.effects, effect)
		}
	}
	if len(a.effects) == 0 {
		return nil
	}
	return a
}

func (a *affixes) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || sig.Kibo {
		return
	}
	for _, effect := range a.effects {
		switch sig.Kind {
		case "equip":
			effect.equip(ctx)
		case "enterField":
			b := effect.buff()
			switch effect.name {
			case "星移·超限":
				b.OverlimitFlat, b.OverlimitCritRate = effect.first, effect.second
			case "星移·劲贯":
				b.CritRate, b.CritDamage = effect.first, effect.second
			default:
				continue
			}
			b.DurationMS = 15000
			ctx.Buff(b)
		case "cast":
			if effect.name == "超限·重锋" && sig.Action == combat.Heavy {
				b := effect.buff()
				b.Stacks = min(4, ctx.BuffStacks(b.Key)+1)
				b.DurationMS, b.OverlimitFlat = 15000, effect.first*float64(b.Stacks)
				ctx.Buff(b)
			}
		case "hit":
			if sig.Damage <= 0 {
				continue
			}
			switch effect.name {
			case "累势":
				if effect.level < 10 {
					continue
				}
				b := effect.buff()
				b.Key += ".damage" // the flat ATK buff remains permanent
				b.Stacks = min(10, ctx.BuffStacks(b.Key)+1)
				b.Damage, b.DurationMS = .012*float64(b.Stacks), 15000
				ctx.Buff(b)
			case "超限强度":
				if sig.Overlimit {
					b := effect.buff()
					b.OverlimitCritRate, b.DurationMS = .10, 15000
					ctx.Buff(b)
				}
			case "劲贯·累势":
				if sig.Action != combat.Light || sig.CritChance <= 0 {
					continue
				}
				a.critStacks.Add(ctx, sig.CritChance, 5, 15000, func(ctx combat.Context, stacks float64) {
					b := effect.buff()
					if stacks == 0 {
						ctx.RemoveBuff(b.Key)
						return
					}
					b.Attack, b.CritDamage = effect.first*stacks, effect.second*stacks
					ctx.Buff(b)
				})
			}
		}
	}
}

// 199999178 每秒检查 199999177 是否满四层。原生计时要求严格超过阈值，
// 在毫秒轴上取 1、1001、2001…；199999179 是独立的 Block 效果，存续期间不刷新。
func watchHeavyCrit(ctx combat.Context, crit combat.Buff) {
	strength := crit.Key
	crit.Key += ".crit"
	crit.Name += "·会心率"
	var check func(combat.Context)
	check = func(ctx combat.Context) {
		if ctx.BuffStacks(strength) == 4 && !ctx.HasBuff(crit.Key) {
			ctx.Buff(crit)
		}
		ctx.After(1000, check)
	}
	ctx.After(1, check)
}

func (e namedAffix) buff() combat.Buff {
	return combat.Buff{Key: "item.affix." + e.name, Name: e.name, Target: "self"}
}

func (e namedAffix) equip(ctx combat.Context) {
	b := e.buff()
	switch e.name {
	case "超限·重锋":
		b.DurationMS, b.OverlimitCritRate = 15000, e.second
		watchHeavyCrit(ctx, b)
		return
	case "累势":
		b.Loadout, b.AttackFlat = true, e.first
	case "凶蚀":
		b.DefensePenetration = e.second
	case "超限会心率":
		b.OverlimitCritRate = e.first
	case "贯击·增伤", "强袭·增伤":
		actions := [2]combat.Action{combat.Light, combat.Heavy}
		if e.name == "强袭·增伤" {
			actions = [2]combat.Action{combat.E, combat.Q}
		}
		for _, action := range actions {
			active := b
			active.Key += "." + string(action)
			active.Action, active.Damage = action, e.first
			ctx.Buff(active)
		}
		return
	default:
		return
	}
	ctx.Buff(b)
}
