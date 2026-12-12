package binghuojiaorong

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "markGain" && sig.Kind != "markConsume" {
		return
	}
	b := combat.Buff{Key: key + "." + sig.Element, Name: name, Target: "self", KiboOnly: true}
	switch sig.Element {
	case "fire":
		b.CritRate = critRatePercent / 100.0
	case "ice":
		b.Attack = attackPercent / 100.0
	default:
		return
	}
	if ctx.Marks(sig.Element) == 0 {
		ctx.RemoveBuff(b.Key)
	} else if !ctx.HasBuff(b.Key) {
		ctx.Buff(b)
	}
}
