package livinglance

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Damage <= 0 || sig.Overlimit || sig.True || sig.Kibo || sig.Action != combat.Heavy {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "livinglance.heavyDamage", Name: "此身为枪", Target: "self", DurationMS: 4000,
		HeavyDamage: heavyDamagePercent[c.grade] / 100,
	})
}
