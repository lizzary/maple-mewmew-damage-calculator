package companionship

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "action" || sig.Slot != ctx.Slot() || sig.Action != combat.E {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "companionship.heavyDamage", Name: "陪伴", Target: "self", DurationMS: 15000,
		HeavyDamage: heavyDamagePercent[c.grade] / 100,
	})
}
