package suanniao

import (
	"math/rand"

	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	tier       int
	random     *rand.Rand
	nextPoison int
}

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if !factor.OwnDamage(ctx, sig) || sig.Periodic {
		return
	}
	if sig.Element == "wood" && ctx.Now() >= c.nextPoison {
		if c.random == nil {
			c.random = combat.NewRand("suanniao", ctx.Slot())
		}
		if c.random.Float64() < poisonChancePercent/100.0 {
			c.nextPoison = ctx.Now() + poisonCooldownMS
			ctx.ApplyPeriodic(combat.PeriodicDamage{
				Key: "suanniao.poison", Name: "植物毒素·中毒", Status: combat.DOTTarget,
				Hit:        combat.Hit{Kibo: true, Element: "none", Ratio: poisonDamagePerTickPercent / 100.0, DefensePenetration: poisonDefensePenetrationPercent / 100.0},
				DurationMS: poisonDurationMS, IntervalMS: poisonTickMS, MaxStacks: poisonMaxStacks,
			})
		}
	}

	// 三次砸地同刻生成烟雾，相同来源只覆盖一次。后两次砸地可享受首段留下的烟雾。
	if sig.Action != combat.Kibo || sig.KiboContact != 1 {
		return
	}
	ctx.Buff(combat.Buff{Key: "suanniao.smoke", Name: "充分入味", Target: "enemy",
		Vulnerability: vulnerabilityPercent / 100.0, DurationMS: smokeDurationMS})
	ctx.Buff(combat.Buff{Key: "suanniao.break", Name: "充分入味", Target: "team",
		BreakEfficiency: breakEfficiencyPercent / 100.0, DurationMS: smokeDurationMS})
	bonus := combat.ScalePercent(breakEfficiencyPercent, extraBreakPer100BreakPowerPercent[c.tier], extraBreakCapPercent[c.tier], ctx.KiboBaseStats().BreakPower/100) - breakEfficiencyPercent/100.0
	ctx.Buff(combat.Buff{Key: "suanniao.extra", Name: "充分入味", Target: "self", KiboOnly: true,
		BreakEfficiency: bonus, DurationMS: smokeDurationMS})
}
