package courtyardrain

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "cast" || sig.Slot != ctx.Slot() || sig.Action != combat.E {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "courtyardrain.crit", Name: "庭有时雨", Target: "self", DurationMS: 12000,
		CritRate: critPercent[c.grade] / 100,
	})
}
