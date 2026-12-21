package kaixinguo

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "battleStart" {
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "team", Unique: true, CritRate: critRatePercent / 100.0, DurationMS: durationMS})
	}
}
