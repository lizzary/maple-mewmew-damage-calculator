package wuqiuwa

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct {
	vulnerability float64
	curse         public.HitDOT
}

func newCard(level int) combat.Attachment {
	return &card{curse: public.HitDOT{Key: "wuqiuwa.curse", Name: "强酸体液·诅咒", Chance: curseChancePercent / 100.0, DurationMS: curseDurationMS, Seed: 500096}, vulnerability: (baseDarkVulnerabilityPercent + extraDarkVulnerabilityCapPercent[level-1]) / 100}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	c.curse.OnEvent(ctx, sig)
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "wuqiuwa.dark", Name: "雾球毒舌", Target: "enemy", Element: "dark",
		Vulnerability: c.vulnerability, DurationMS: durationMS})
}
