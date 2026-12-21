package painless

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "heal" && sig.Slot == ctx.Slot() && !sig.Kibo && sig.Action == combat.Q && sig.TargetSlot > 0 {
		ctx.Buff(combat.Buff{Key: "painless.attack", Name: "一点都不痛", Target: "team", PartnerOnly: true, Unique: true, TargetSlot: sig.TargetSlot, Attack: attackPercent[c.grade] / 100, DurationMS: 20000})
	}
}
