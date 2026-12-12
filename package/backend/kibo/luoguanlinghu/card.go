package luoguanlinghu

import "maple/combat"

type card struct{ critRate float64 }

func newCard(level int) combat.Attachment {
	return card{critRate: (baseCritRatePercent + extraCritRateCapPercent[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "luoguanlinghu.crit", Name: "萝冠之息", Target: "team",
		CritRate: c.critRate, DurationMS: durationMS})
	ctx.AddMarks("wood", 1)
	// 华贵皮毛的免控只影响奇波自身；木桩不施加控制。
	ctx.Buff(combat.Buff{Key: "luoguanlinghu.fur", Name: "华贵皮毛", Target: "team",
		CritDamage: critDamagePercent / 100.0, OverlimitCritRate: overlimitCritRatePercent / 100.0, DurationMS: furDurationMS})
}
