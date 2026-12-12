package qieyingzhiyi

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct {
	crit, diveHeal float64
	bite           public.WildBite
}

func newCard(skillLevel int) combat.Attachment {
	return &card{crit: (baseCritRatePercent + extraCritCap[skillLevel-1]) / 100, bite: public.WildBite{BaseHP: baseHP}}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	c.bite.OnEvent(ctx, sig)
	switch sig.Kind {
	case "equip":
		c.diveHeal = public.LevelStat(sig.Build.Kibo, baseAttack) * diveHealPercent / 100 / public.LevelStat(sig.Build.Kibo, baseHP)
		ctx.Buff(combat.Buff{Key: "qieyingzhiyi.shadow", Name: "影舞", Target: "self", KiboOnly: true, Requires: combat.WoundTarget, CritDamage: woundCritDamagePercent / 100.0})
	case "kibo":
		public.BuffElementPair(ctx, "dark", combat.Buff{Key: "qieyingzhiyi.crit", Name: "暗影爪袭", CritRate: c.crit, DurationMS: 16000})
		// 单木桩默认俯冲命中，只登记裂伤与自疗，不产生伤害事件。
		ctx.Buff(combat.Buff{Key: "qieyingzhiyi.wound", Name: "裂伤", Target: "enemy", Status: combat.WoundTarget, DurationMS: woundDurationMS})
		if ctx.KiboHPFraction() < 1 {
			ctx.SetKiboHPFraction("暗影爪袭", ctx.KiboHPFraction()+c.diveHeal)
		}
	}
}
