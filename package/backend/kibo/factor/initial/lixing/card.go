package lixing

import "maple/combat"

type card struct{ used bool }

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kiboHP" || sig.Slot != ctx.Slot() || c.used || ctx.KiboHPFraction() >= hpThresholdPercent/100.0 {
		return
	}
	c.used = true
	ctx.Heal(combat.Heal{Name: name, Kibo: true, IncludeKibo: true, RecipientHPFraction: healMaxHPPercent / 100.0})
}
