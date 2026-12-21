package baoxiangguai

import "maple/combat"

type card struct {
	tier int
}

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || !sig.Kibo || sig.Action != combat.Kibo || sig.KiboContact != 1 || sig.Damage <= 0 {
		return
	}
	// 雾气首击后减抗。逆向转化需要奇波自身受到持续伤害，木桩无法触发。
	vulnerability := combat.ScalePercent(baseDarkVulnerabilityPercent, extraDarkVulnerabilityPer100AttackPercent[c.tier], extraDarkVulnerabilityCapPercent[c.tier], ctx.KiboBaseStats().Attack/100)
	ctx.Buff(combat.Buff{Key: "baoxiangguai.dark", Name: "幽幽雾气", Target: "enemy", Unique: true, Element: "dark",
		Vulnerability: vulnerability, DurationMS: vulnerabilityDurationMS})

	// 所有接触同刻叠毒，爆发不增加层数。每秒只结算一组伤害和一次削韧。
	ctx.ApplyPeriodic(combat.PeriodicDamage{
		Key: "baoxiangguai.poison", Name: "中毒", Status: combat.DOTTarget,
		Hit: combat.Hit{Kibo: true, Element: "none", Ratio: poisonDamagePerTickPercent / 100.0,
			DefensePenetration: poisonDefensePenetrationPercent / 100.0, ToughnessRatio: poisonToughnessRatio},
		DurationMS: poisonDurationMS, IntervalMS: poisonTickMS, MaxStacks: poisonMaxStacks, StacksPerApply: mistHits,
	})
}
