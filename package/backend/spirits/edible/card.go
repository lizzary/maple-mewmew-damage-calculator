package edible

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "markConsume" || sig.Slot != ctx.Slot() || sig.Action != combat.Heavy || (sig.Element != "water" && sig.Element != "wood") {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "edible.breakEfficiency", Name: "可以吃吗", Target: "self", DurationMS: 12000,
		BreakEfficiency: breakEfficiencyPercent[c.grade] / 100,
	})
}
