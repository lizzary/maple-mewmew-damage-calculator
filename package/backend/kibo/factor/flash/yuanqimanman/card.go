package yuanqimanman

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "battleStart" {
		ctx.After(intervalMS, c.tick)
	}
}

func (c *card) tick(ctx combat.Context) {
	const heal = healMaxHPPercent / 100.0
	ctx.Heal(combat.Heal{Name: name, Kibo: true, IncludeKibo: true, TargetSlot: ctx.Slot(), RecipientHPFraction: heal})
	ctx.After(intervalMS, c.tick)
}
