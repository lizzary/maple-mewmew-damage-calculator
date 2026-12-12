package congrong

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "battleStart" {
		ctx.After(intervalMS, c.tick)
	}
}

func (c *card) tick(ctx combat.Context) {
	ctx.RestoreKiboEnergy(energy, 0)
	ctx.After(intervalMS, c.tick)
}
