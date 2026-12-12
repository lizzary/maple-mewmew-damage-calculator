package juicestone

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "action" || sig.Slot != ctx.Slot() || sig.Action != combat.Heavy {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "juicestone.breakEfficiency", Name: "汁石就是力量", Target: "self", DurationMS: 10000,
		BreakEfficiency: breakEfficiencyPercent[c.grade] / 100,
	})
}
