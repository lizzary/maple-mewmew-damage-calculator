package yemaoxiao

import (
	"math/rand"

	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	tier   int
	random *rand.Rand
}

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if !factor.OwnDamage(ctx, sig) || sig.KiboContact == 0 {
		return
	}
	if sig.Action == combat.Kibo && sig.KiboContact == 1 {
		vulnerability := combat.ScalePercent(baseDarkVulnerabilityPercent, extraDarkVulnerabilityPer100OverlimitPercent[c.tier], extraDarkVulnerabilityCapPercent[c.tier], ctx.KiboBaseStats().Overlimit/100)
		ctx.Buff(combat.Buff{Key: "yemaoxiao.dark", Name: "暗影下压", Target: "enemy", Unique: true, Element: "dark",
			Vulnerability: vulnerability, DurationMS: durationMS})
	}
	if c.random == nil {
		c.random = combat.NewRand("yemaoxiao", ctx.Slot())
	}
	if c.random.Float64() < extraHitChancePercent/100.0 {
		ctx.Hit(combat.Hit{Name: clawName, Kibo: true, Element: "none", Ratio: extraHitDamagePercent / 100.0, ToughnessRatio: extraHitToughnessRatio})
	}
}
