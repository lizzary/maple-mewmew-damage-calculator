package observation

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "heal" || sig.Slot != ctx.Slot() || sig.Kibo || sig.TargetSlot <= 0 {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "observation.attack", Name: "暗中观察", Target: "team", PartnerOnly: true, Unique: true, DurationMS: 8000,
		TargetSlot: sig.TargetSlot, Attack: attackPercent[c.grade] / 100,
	})
}
