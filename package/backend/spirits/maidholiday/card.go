package maidholiday

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != combat.BeforeHit || sig.Slot != ctx.Slot() || sig.Damage <= 0 || sig.Kibo || sig.True || sig.Element != "thunder" {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "maidholiday.heavyDamage", Name: "女仆的疗养日", Target: "self", DurationMS: 5000,
		HeavyDamage: heavyDamagePercent[c.grade] / 100,
	})
}
