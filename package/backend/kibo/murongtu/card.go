package murongtu

import "maple/combat"

type card struct{ cast, tier int }

func newCard(level int) combat.Attachment { return &card{tier: level - 1} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "kibo.warmth", Name: "暖绒绒", Target: "team", Unique: true, HealingReceived: warmthPercent / 100.0})
	case "kibo":
		c.cast++
		cast := c.cast
		for tick := 1; tick <= ticks; tick++ {
			ctx.After(tick*tickMS, func(ctx combat.Context) {
				if c.cast == cast {
					ctx.Heal(combat.Heal{Name: "紧急治疗", Action: combat.Kibo, IncludeKibo: true, Amount: ctx.KiboStats().Attack * healPerTickAttackPercent[c.tier] / 100})
				}
			})
		}
	}
}
