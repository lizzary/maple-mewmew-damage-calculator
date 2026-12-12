package lanyinhua

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct {
	windPerStack float64
	cast         int
}

func newCard(level int) combat.Attachment {
	return &card{windPerStack: (baseWindDamagePercent + extraWindDamageCapPercent[level-1]) / 100}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		public.FlowerSpirit(ctx, "lanyinhua")
	case "kibo":
		c.cast++
		cast := c.cast
		for tick := 1; tick <= ticks; tick++ {
			ctx.After(tick*tickMS, func(ctx combat.Context) {
				if c.cast != cast {
					return
				}
				ctx.Buff(combat.Buff{Key: "lanyinhua.wind", Name: "飞绒漫舞", Target: "team", Element: "wind",
					Damage: float64(min(tick, maxStacks)) * c.windPerStack, DurationMS: durationMS})
			})
		}
	}
}
