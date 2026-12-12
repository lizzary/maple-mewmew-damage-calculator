package baoxiangguai

import "maple/combat"

type card struct {
	vulnerability float64
	cast          int
}

func newCard(level int) combat.Attachment {
	return &card{vulnerability: (baseDarkVulnerabilityPercent + extraDarkVulnerabilityCapPercent[level-1]) / 100}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	// 雾气持续接触木桩，每次命中刷新减抗和中毒。逆向转化需奇波自身被施加持续伤害。
	c.cast++
	cast := c.cast
	for delay := 0; delay < mistDurationMS; delay += mistTickMS {
		ctx.After(delay, func(ctx combat.Context) {
			if c.cast != cast {
				return
			}
			ctx.Buff(combat.Buff{Key: "baoxiangguai.dark", Name: "幽幽雾气", Target: "enemy", Element: "dark",
				Vulnerability: c.vulnerability, DurationMS: vulnerabilityDurationMS})
			ctx.Buff(combat.Buff{Key: "baoxiangguai.poison", Name: "中毒", Target: "enemy", Status: combat.DOTTarget, DurationMS: poisonDurationMS})
		})
	}
}
