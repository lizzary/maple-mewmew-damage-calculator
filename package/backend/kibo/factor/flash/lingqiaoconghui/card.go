package lingqiaoconghui

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "hit" && sig.Slot == ctx.Slot() && sig.Kibo && sig.Damage > 0 {
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "enemy", ElementalVulnerability: elementalVulnerabilityPercent / 100.0, DurationMS: durationMS})
	}
}
