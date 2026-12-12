package yingtianerxing

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "weatherStart":
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "self", KiboOnly: true, Attack: attackPercent / 100.0})
	case "weatherEnd":
		ctx.RemoveBuff(key)
	}
}
