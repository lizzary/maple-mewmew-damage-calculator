package yemaoxiao

import "maple/combat"

type card struct{ vulnerability float64 }

func newCard(level int) combat.Attachment {
	return card{vulnerability: (baseDarkVulnerabilityPercent + extraDarkVulnerabilityCapPercent[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "yemaoxiao.dark", Name: "暗影下压", Target: "enemy", Element: "dark",
		Vulnerability: c.vulnerability, DurationMS: durationMS})
	// 撕裂之爪的额外伤害只来自奇波自身命中。
}
