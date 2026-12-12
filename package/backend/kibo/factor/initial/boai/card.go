package boai

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		ctx.Heal(combat.Heal{Name: name, Kibo: true, IncludeKibo: true, RecipientHPFraction: healMaxHPPercent / 100.0})
	}
}
