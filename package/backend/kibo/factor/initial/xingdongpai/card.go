package xingdongpai

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct{ count int }

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if !factor.OwnDamage(ctx, sig) {
		return
	}
	c.count++
	if c.count == hits {
		c.count = 0
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "self", KiboOnly: true, Attack: attackPercent / 100.0, DurationMS: durationMS})
	}
}
