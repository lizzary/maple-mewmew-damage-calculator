package newlife

import "maple/combat"

type card struct {
	grade     int
	markUntil int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "markGain":
		// Wind and wood marks belong to the party, including gains from teammates.
		if sig.Element == "wind" || sig.Element == "wood" {
			c.markUntil = ctx.Now() + markWindowMS
		}
	case "cast":
		if sig.Slot == ctx.Slot() && sig.Action == combat.Heavy && ctx.Now() < c.markUntil {
			ctx.Buff(combat.Buff{
				Key: "newlife.attack", Name: "新生·全队攻击", Target: "team", PartnerOnly: true, Unique: true,
				DurationMS: durationMS, Attack: attackPercent[c.grade] / 100,
			})
		}
	}
}
