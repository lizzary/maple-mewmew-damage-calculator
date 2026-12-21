package wuqiuwa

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
	if !factor.OwnDamage(ctx, sig) || sig.Periodic {
		return
	}
	if sig.Action == combat.Kibo && sig.KiboContact == 1 {
		vulnerability := combat.ScalePercent(baseDarkVulnerabilityPercent, extraDarkVulnerabilityPer100AttackPercent[c.tier], extraDarkVulnerabilityCapPercent[c.tier], ctx.KiboBaseStats().Attack/100)
		ctx.Buff(combat.Buff{Key: "wuqiuwa.dark", Name: "雾球毒舌", Target: "enemy", Unique: true, Element: "dark",
			Vulnerability: vulnerability, DurationMS: durationMS})
	}
	if c.random == nil {
		c.random = combat.NewRand("wuqiuwa", ctx.Slot())
	}
	if c.random.Float64() < curseChancePercent/100.0 {
		ctx.ApplyPeriodic(combat.PeriodicDamage{
			Key: "kibo.curse", Name: "强酸体液·诅咒", Status: combat.DOTTarget,
			Hit:        combat.Hit{Kibo: true, Element: "none", Ratio: curseDamagePerTickPercent / 100.0},
			DurationMS: curseDurationMS, IntervalMS: curseTickMS, MaxStacks: curseMaxStacks, BlockReapply: true, FinalRatio: curseFinalDamagePercent / 100.0,
		})
	}
}
