package climbingcub

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "shield" && sig.TargetSlot == ctx.Slot() && ctx.Active() {
		ctx.Buff(combat.Buff{Key: "climbingcub.attack", Name: "攀高的幼崽", Target: "team", PartnerOnly: true, Unique: true, Attack: attackPercent[c.grade] / 100, DurationMS: 20000})
	}
}
