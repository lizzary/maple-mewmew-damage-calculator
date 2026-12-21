package luoguanlinghu

import "maple/combat"

type card struct{ tier int }

func newCard(level int) combat.Attachment {
	return card{tier: level - 1}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	critRate := combat.ScalePercent(baseCritRatePercent, extraCritRatePer10CritRatePercent[c.tier], extraCritRateCapPercent[c.tier], ctx.KiboBaseStats().CritRate/.1)
	ctx.Buff(combat.Buff{Key: "luoguanlinghu.crit", Name: "萝冠之息", Target: "team", Unique: true,
		CritRate: critRate, DurationMS: durationMS})
	ctx.AddMarks("wood", woodMarks)
	// 华贵皮毛的免控只影响奇波自身；木桩不施加控制。
	ctx.Buff(combat.Buff{Key: "luoguanlinghu.fur", Name: "华贵皮毛", Target: "team", Unique: true,
		CritDamage: critDamagePercent / 100.0, OverlimitCritRate: overlimitCritRatePercent / 100.0, DurationMS: furDurationMS})
}
