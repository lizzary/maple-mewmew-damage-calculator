package liebao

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
	if !factor.OwnDamage(ctx, sig) || sig.Periodic {
		return
	}
	if c.random == nil {
		c.random = combat.NewRand("liebao", ctx.Slot())
	}
	if c.random.Float64() < burnChancePercent/100.0 {
		ctx.ApplyPeriodic(combat.PeriodicDamage{
			Key: "kibo.burn", Name: "引火体质·燃烧", Status: combat.DOTTarget,
			Hit:        combat.Hit{Kibo: true, Element: "fire", Ratio: burnDamagePerTickPercent / 100.0},
			DurationMS: burnDurationMS, IntervalMS: burnTickMS, MaxStacks: 1,
		})
	}
}
