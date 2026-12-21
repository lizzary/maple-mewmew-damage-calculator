package yanzongbazhu

import (
	"math/rand"

	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	debuffed bool
	random   *rand.Rand
}

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		c.debuffed = false
	}
	if !factor.OwnDamage(ctx, sig) || sig.Periodic {
		return
	}
	if sig.Action == combat.Kibo && !c.debuffed {
		c.debuffed = true
		ctx.Buff(combat.Buff{Key: "yanzongbazhu.breakTaken", Name: "架势被破坏效率提高·大", Target: "enemy", Unique: true, BreakTaken: breakTakenPercent / 100.0, DurationMS: durationMS})
	}

	if c.random == nil {
		c.random = combat.NewRand("yanzongbazhu", ctx.Slot())
	}
	if c.random.Float64() < burnChancePercent/100.0 {
		ctx.ApplyPeriodic(combat.PeriodicDamage{
			Key: "kibo.burn", Name: "引火体质·燃烧", Status: combat.DOTTarget,
			Hit:        combat.Hit{Kibo: true, Element: "fire", Ratio: burnPercent / 100.0},
			DurationMS: burnDurationMS, IntervalMS: 1000, MaxStacks: 1,
		})
	}
}
