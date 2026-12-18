package edible

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19001201、19001205 检查重击的水/木引爆（899/599）命中后事件。
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Kibo || sig.Damage <= 0 || sig.Action != combat.Heavy ||
		!sig.Overlimit || (sig.Element != "water" && sig.Element != "wood") {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "edible.breakEfficiency", Name: "可以吃吗", Target: "self", DurationMS: 12000,
		BreakEfficiency: breakEfficiencyPercent[c.grade] / 100,
	})
}
