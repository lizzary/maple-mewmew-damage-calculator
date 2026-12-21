package mealsoon

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "markConsume" && sig.Slot == ctx.Slot() && sig.Count > 0 && !sig.Kibo && sig.Action != combat.Kibo {
		ctx.Buff(combat.Buff{Key: "mealsoon.attack", Name: "美味稍等片刻", Target: "team", PartnerOnly: true, Unique: true, Attack: attackPercent[c.grade] / 100, DurationMS: 24000})
	}
}
