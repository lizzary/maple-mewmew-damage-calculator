package qieyingzhiyi

import "maple/combat"

type card struct{ crit float64 }

func newCard(skillLevel int) combat.Attachment {
	return card{crit: (baseCritRatePercent + extraCritCap[skillLevel-1]) / 100}
}
func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	// 搭档需为暗属性；其他搭档仅奇波自身取得暴击率。裂伤、影舞和野性撕咬均依赖奇波造成伤害。
	ctx.Buff(combat.Buff{Key: "qieyingzhiyi.crit", Name: "暗影爪袭", Target: "self", KiboOnly: !ctx.HasElement("dark"), CritRate: c.crit, DurationMS: 16000})
}
