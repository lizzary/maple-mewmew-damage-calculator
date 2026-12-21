package public

import "maple/combat"

// SetBonuses grants each threshold once per owner, independent of item order.
func SetBonuses(items map[string]combat.Gear, build []combat.GearBuild) []combat.Attachment {
	counts := make(map[string]int)
	var bonuses []combat.Attachment
	for _, item := range build {
		set := items[item.ID].Set
		if set == "" {
			continue
		}
		counts[set]++
		switch counts[set] {
		case 2, 4:
			bonuses = append(bonuses, &setBonus{name: set, threshold: counts[set]})
		}
	}
	return bonuses
}

type setBonus struct {
	name      string
	threshold int
	readyAt   int
	crits     combat.CritStacks
}

func (b *setBonus) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || sig.Kibo {
		return
	}
	if b.threshold == 2 {
		if sig.Kind != "equip" {
			return
		}
		buff := combat.Buff{Key: b.name + ".2", Loadout: true, Name: b.name + "·二件套", Target: "self"}
		switch b.name {
		case "长空协奏", "陷阵勇志":
			buff.OverlimitFlat = 120
		case "星月齐音":
			buff.OverlimitCritRate = .08
		case "藏锋破势":
			buff.CritRate = .08
		case "昂扬巡礼", "行旅磨锋":
			buff.Attack = .10
		case "摧锋", "隙间锐影":
			buff.BreakEfficiency = .15
		case "愈伤的慈悲":
			buff.HealingBonus = .20
		case "复奏之章":
			buff.EnergyRecharge = .10
		default:
			return
		}
		ctx.Buff(buff)
		return
	}
	buff := combat.Buff{Key: b.name + ".4", Name: b.name + "·四件套", Target: "self", DurationMS: 15000}
	switch b.name {
	case "长空协奏":
		if sig.Kind != "markConsume" || sig.Count == 0 {
			return
		}
		buff.Stacks = min(3, ctx.BuffStacks(buff.Key)+1)
		buff.OverlimitDamage = .08 * float64(buff.Stacks)
	case "星月齐音":
		switch {
		case sig.Kind == "enterField":
			buff.Key += ".entry"
			buff.DurationMS, buff.Overlimit = 30000, .16
		case sig.Kind == "hit" && sig.Overlimit && sig.Damage > 0:
			buff.DefensePenetration = .08
		default:
			return
		}
	case "藏锋破势":
		if sig.Kind == "hit" && sig.Damage > 0 && sig.CritChance > 0 {
			b.crits.Add(ctx, sig.CritChance, 10, 15000, func(ctx combat.Context, stacks float64) {
				if stacks == 0 {
					ctx.RemoveBuff(buff.Key)
					return
				}
				buff.DurationMS, buff.CritDamage = 0, .035*stacks
				ctx.Buff(buff)
			})
		}
		return
	case "昂扬巡礼":
		switch {
		case sig.Kind == "enterField":
			buff.Key += ".entry"
			buff.DurationMS, buff.Attack = 30000, .12
		case sig.Kind == "hit" && sig.TargetBroken:
			buff.Attack = .08
		default:
			return
		}
	case "行旅磨锋":
		if sig.Kind != "action" || sig.Action != combat.E {
			return
		}
		buff.Target, buff.DurationMS, buff.ElementalDamage = "team", 30000, .25
	case "陷阵勇志":
		if sig.Kind != "action" || sig.Action != combat.Q {
			return
		}
		buff.Target, buff.DurationMS, buff.OverlimitDamage = "team", 30000, .20
	case "摧锋":
		if sig.Kind != "cast" || (sig.Action != combat.Light && sig.Action != combat.Heavy) {
			return
		}
		// 199999112 的 combineType=4，同一接收者共用六层和到期时间。
		buff.Stacks = min(6, ctx.BuffStacks(buff.Key)+1)
		buff.Target, buff.DurationMS, buff.Damage = "team", 30000, .025*float64(buff.Stacks)
	case "隙间锐影":
		if sig.Kind != "hit" || (sig.Action != combat.E && sig.Action != combat.Heavy) || sig.Damage <= 0 || sig.Overlimit {
			return
		}
		buff.Target, buff.DurationMS, buff.BreakTaken = "enemy", 30000, .35
	case "愈伤的慈悲":
		if sig.Kind != "heal" || sig.TargetSlot == 0 {
			return
		}
		buff.Target, buff.TargetSlot, buff.DurationMS, buff.Attack = "team", sig.TargetSlot, 30000, .15
	case "复奏之章":
		// 19998225 连接触发器 199999140（间隔 12 秒）和 199999183（持续 30 秒）。
		if sig.Kind != "action" || sig.Action != combat.E || ctx.Now() < b.readyAt {
			return
		}
		b.readyAt = ctx.Now() + 12000
		buff.Target, buff.DurationMS, buff.EnergyRecharge = "team", 30000, .20
	default:
		return
	}
	// 199999109/108/112/183 的目标 15 为全体角色。目标 1 分别指向
	// 受疗角色（189）和受击敌人（115）。同一目标的同名效果跨穿戴者刷新。
	buff.PartnerOnly = buff.Target == "team"
	buff.Unique = buff.Target == "team" || buff.Target == "enemy"
	ctx.Buff(buff)
}
