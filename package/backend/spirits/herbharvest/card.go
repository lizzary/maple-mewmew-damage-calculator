package herbharvest

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "cast" || sig.Slot != ctx.Slot() || sig.Action != combat.E {
		return
	}
	ctx.Heal(combat.Heal{Name: "药草大丰收", RecipientHPFraction: maxHPHealPercent[c.grade] / 100})
	ctx.Buff(combat.Buff{
		Key: "herbharvest.critDamage", Name: "药草大丰收", Target: "team", DurationMS: 15000,
		CritDamage: critDamagePercent[c.grade] / 100,
	})
}
