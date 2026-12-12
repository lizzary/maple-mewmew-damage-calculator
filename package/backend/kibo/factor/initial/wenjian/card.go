package wenjian

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "battleStart" {
		ctx.After(intervalMS, c.tick)
	}
}

func (c *card) tick(ctx combat.Context) {
	ctx.Buff(combat.Buff{Key: key, Name: name, Target: "self", KiboOnly: true, Attack: attackPercent / 100.0, Defense: defensePercent / 100.0, DurationMS: durationMS})
	ctx.After(intervalMS, c.tick)
}
