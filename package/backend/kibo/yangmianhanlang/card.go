package yangmianhanlang

import (
	"math/rand"

	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	random *rand.Rand
}

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		ctx.AddMarks("earth", earthMarks)
	}
	if !factor.OwnDamage(ctx, sig) || sig.KiboContact == 0 {
		return
	}
	if sig.Action == combat.Kibo && sig.KiboContact == 3 {
		ctx.ApplyPeriodic(combat.PeriodicDamage{
			Key: "kibo.wound", Name: "裂伤", Status: combat.WoundTarget,
			Hit:        combat.Hit{Kibo: true, Element: "none", Ratio: woundDamagePerTickPercent / 100.0},
			DurationMS: woundDurationMS, IntervalMS: woundTickMS, MaxStacks: woundMaxStacks,
		})
	}
	if c.random == nil {
		c.random = combat.NewRand("yangmianhanlang", ctx.Slot())
	}
	if c.random.Float64() < extraHitChancePercent/100.0 {
		ctx.Hit(combat.Hit{Name: clawName, Kibo: true, Element: "none", Ratio: extraHitDamagePercent / 100.0, ToughnessRatio: extraHitToughnessRatio})
	}
}
