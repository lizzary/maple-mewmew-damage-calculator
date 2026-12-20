package qieyingzhiyi

import "maple/combat"

type card struct {
	tier int
}

func newCard(level int) combat.Attachment { return &card{tier: level - 1} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "qieyingzhiyi.shadow", Name: "影舞", Target: "self", KiboOnly: true, Requires: combat.WoundTarget, CritDamage: woundCritDamagePercent / 100.0})
	case "kibo":
		crit := combat.ScalePercent(baseCritRatePercent, perUnit[c.tier], extraCritCap[c.tier], ctx.KiboBaseStats().Attack/100)
		combat.BuffElementPair(ctx, "dark", combat.Buff{Key: "qieyingzhiyi.crit", Name: "暗影爪袭", CritRate: crit, DurationMS: buffDurationMS})
	case "hit":
		if !sig.Kibo || sig.Damage <= 0 {
			return
		}
		stats := ctx.KiboStats()
		if sig.Name == diveName && sig.KiboContact == clawHits+1 && ctx.KiboHPFraction() < 1 {
			ctx.SetKiboHPFraction("暗影爪袭", ctx.KiboHPFraction()+stats.Attack*diveHealPercent/100/stats.HP)
		}
		// 第 206 帧的第二次俯冲在伤害后注入裂伤（14003）。
		if sig.Name == diveName && sig.KiboContact == clawHits+2 {
			ctx.ApplyPeriodic(combat.PeriodicDamage{
				Key: "kibo.wound", Name: "裂伤", Status: combat.WoundTarget,
				Hit:        combat.Hit{Kibo: true, Element: "none", Ratio: woundPercent / 100.0},
				DurationMS: woundDurationMS, IntervalMS: 1000, MaxStacks: woundMaxStacks,
			})
		}
		if ctx.KiboHPFraction() < 1 {
			ctx.SetKiboHPFraction("野性撕咬", ctx.KiboHPFraction()+sig.Damage*lifeStealPercent/100/stats.HP)
		}
	}
}
