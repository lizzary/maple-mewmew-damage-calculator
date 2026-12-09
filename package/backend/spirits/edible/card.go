package edible

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "markConsume" || sig.Slot != ctx.Slot() || sig.Action != combat.Heavy || (sig.Element != "water" && sig.Element != "wood") {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "edible.breakEfficiency", Name: "可以吃吗", Target: "self", DurationMS: 12000,
		BreakEfficiency: breakEfficiencyPercent / 100.0,
	})
}
