package morefirepower

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "cast" && sig.Action == combat.E && sig.Slot == ctx.Slot() {
		ctx.Buff(combat.Buff{Key: "morefirepower.break", Name: "加大火力", Target: "self", BreakEfficiency: breakPercent[c.grade] / 100, DurationMS: 16000})
	}
}
