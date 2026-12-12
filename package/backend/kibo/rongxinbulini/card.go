package rongxinbulini

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct{ sweet factor.Stacks }

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		ctx.AddMarks("light", lightMarks)
	}
	if factor.OwnDamage(ctx, sig) && sig.Action == combat.Kibo {
		const duration = attackDurationSeconds * 1000
		n := c.sweet.Add(ctx.Now(), maxAttackStacks, duration)
		ctx.Buff(combat.Buff{Key: "rongxinbulini.sweet", Name: "弹跳甜心", Target: "self", KiboOnly: true, Attack: n * attackPerHitPercent / 100, DurationMS: duration})
	}
}
