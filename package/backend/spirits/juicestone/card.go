package juicestone

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "action" || sig.Slot != ctx.Slot() || sig.Action != combat.Heavy {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "juicestone.breakEfficiency", Name: "汁石就是力量", Target: "self", DurationMS: 10000,
		BreakEfficiency: breakEfficiencyPercent / 100.0,
	})
}
