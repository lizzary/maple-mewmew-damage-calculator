package wuqiuwa

import "maple/combat"

type card struct{ vulnerability float64 }

func newCard(level int) combat.Attachment {
	return card{vulnerability: (baseDarkVulnerabilityPercent + extraDarkVulnerabilityCapPercent[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "wuqiuwa.dark", Name: "雾球毒舌", Target: "enemy", Element: "dark",
		Vulnerability: c.vulnerability, DurationMS: durationMS})
	// 强酸体液依赖奇波自身造成伤害，不用搭档命中代触发诅咒。
}
