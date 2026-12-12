package manyinhua

import "maple/combat"

type card struct {
	entry, cast int
}

func newCard(int) combat.Attachment { return &card{} }

const growthKey = "manyinhua.growth"

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 离场只清除光合叶片，不中断已经施放的木能领域。
	if sig.Kind == "switch" && sig.Slot != ctx.Slot() {
		c.entry++
		ctx.RemoveBuff(growthKey)
		return
	}
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "battleStart", "enterField":
		c.entry++
		c.grow(ctx, c.entry, 1)
	case "kibo":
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

func (c *card) grow(ctx combat.Context, entry, tick int) {
	ctx.After(growthTickMS, func(ctx combat.Context) {
		if entry != c.entry || !ctx.Active() {
			return
		}
		bonus := min(growthCapPercent, float64(tick)*growthPerTickPercent) / 100
		ctx.Buff(combat.Buff{Key: growthKey, Name: "光合叶片", Target: "self", KiboOnly: true,
			Attack: bonus, Defense: bonus})
		if tick < growthCapPercent/growthPerTickPercent {
			c.grow(ctx, entry, tick+1)
		}
	})
}
