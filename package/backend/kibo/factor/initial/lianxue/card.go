package lianxue

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "hit" && sig.Kibo && sig.Slot == ctx.Slot() && sig.Action == combat.Kibo {
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "enemy", Unique: true, Element: "ice", Vulnerability: iceVulnerabilityPercent / 100.0, DurationMS: durationMS})
	}
}
