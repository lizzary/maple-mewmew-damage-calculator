package starseed

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	partnerSkill := sig.Kind == "kibo" && sig.Build.Kibo != nil
	if sig.Slot == ctx.Slot() && (partnerSkill || sig.Kind == "cast" && sig.Action == combat.E) {
		ctx.Buff(combat.Buff{Key: "starseed.fire", Name: "星之种", Target: "self", Element: "fire", Damage: fireDamagePercent / 100.0, DurationMS: 8000})
	}
}
