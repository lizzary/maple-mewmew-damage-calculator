package mealsoon

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "markConsume" && sig.Slot == ctx.Slot() && sig.Count > 0 {
		ctx.Buff(combat.Buff{Key: "mealsoon.attack", Name: "美味稍等片刻", Target: "team", Attack: attackPercent / 100.0, DurationMS: 24000})
	}
}
