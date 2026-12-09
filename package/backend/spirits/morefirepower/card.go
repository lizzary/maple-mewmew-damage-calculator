package morefirepower

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "cast" && sig.Action == combat.E && sig.Slot == ctx.Slot() {
		ctx.Buff(combat.Buff{Key: "morefirepower.break", Name: "加大火力", Target: "self", BreakEfficiency: breakPercent / 100.0, DurationMS: 16000})
	}
}
