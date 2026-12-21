package herbharvest

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19003501 的触发器 6 在 E 结算后才治疗并增益。
	if sig.Kind != "action" || sig.Slot != ctx.Slot() || sig.Action != combat.E {
		return
	}
	ctx.Heal(combat.Heal{Name: "药草大丰收", RecipientHPFraction: maxHPHealPercent[c.grade] / 100})
	ctx.Buff(combat.Buff{
		Key: "herbharvest.critDamage", Name: "药草大丰收", Target: "team", PartnerOnly: true, Unique: true, DurationMS: 15000,
		CritDamage: critDamagePercent[c.grade] / 100,
	})
}
