package kungfu

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "action" || sig.Slot != ctx.Slot() || sig.Action != combat.E || ctx.Marks("earth") < 2 {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "kungfu.attack", Name: "功夫是这样的！", Target: "team", PartnerOnly: true, Unique: true, DurationMS: 12000,
		Attack: teamAttackPercent[c.grade] / 100,
	})
}
