package starseed

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	partnerSkill := sig.Kind == "kibo" && sig.Build.Kibo != nil
	if sig.Slot == ctx.Slot() && (partnerSkill || sig.Kind == "cast" && sig.Action == combat.E) {
		ctx.Buff(combat.Buff{Key: "starseed.fire", Name: "星之种", Target: "self", Element: "fire", Damage: fireDamagePercent[c.grade] / 100, DurationMS: 8000})
	}
}
