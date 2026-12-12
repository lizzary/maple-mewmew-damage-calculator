package manyinhua

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct {
	growth public.Photosynthesis
	cast   int
}

func newCard(int) combat.Attachment { return &card{} }

const growthKey = "manyinhua.growth"

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	c.growth.OnEvent(ctx, sig, growthKey)
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		ctx.Buff(combat.Buff{Key: "manyinhua.shield", Name: "蔓音回响·护盾", Target: "team",
			Shield: combat.Missing, DurationMS: shieldDurationMS})
		c.cast++
		cast := c.cast
		for tick := 1; tick <= ticks; tick++ {
			ctx.After(tick*tickMS, func(ctx combat.Context) {
				if c.cast == cast {
					ctx.Heal(combat.Heal{Name: "蔓音回响", Action: combat.Kibo, Amount: combat.Missing})
				}
			})
		}
	}
}
