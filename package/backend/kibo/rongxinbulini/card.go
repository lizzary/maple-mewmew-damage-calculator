package rongxinbulini

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct{ sweet factor.Stacks }

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "kibo":
		ctx.AddMarks("light", lightMarks)
	case combat.BeforeHit:
		// 弹跳甜心（520201001）在每次特技直击取面板前叠攻。
		if !sig.Kibo || sig.Action != combat.Kibo || sig.KiboContact == 0 || sig.Damage <= 0 {
			return
		}
		const duration = attackDurationSeconds * 1000
		n := c.sweet.Add(ctx.Now(), maxAttackStacks, duration)
		ctx.Buff(combat.Buff{Key: "rongxinbulini.sweet", Name: "弹跳甜心", Target: "self", KiboOnly: true, Attack: n * attackPerHitPercent / 100, DurationMS: duration})
	}
}
