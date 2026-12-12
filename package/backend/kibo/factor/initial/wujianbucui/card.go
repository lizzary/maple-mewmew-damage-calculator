package wujianbucui

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct{ stacks factor.Stacks }

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if factor.OwnDamage(ctx, sig) {
		stacks := c.stacks.Add(ctx.Now(), maxStacks, durationMS)
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "self", KiboOnly: true, BreakEfficiency: stacks * breakEfficiencyPercent / 100, DurationMS: durationMS})
	}
}
