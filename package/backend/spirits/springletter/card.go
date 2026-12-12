package springletter

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Damage <= 0 || !sig.Overlimit || sig.Element != "wind" {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "springletter.damage", Name: "桃芳春笺", Target: "self", DurationMS: 12000,
		Element: "wind", Damage: windDamagePercent[c.grade] / 100,
	})
}
