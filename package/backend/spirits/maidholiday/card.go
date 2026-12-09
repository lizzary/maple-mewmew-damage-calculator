package maidholiday

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Damage <= 0 || sig.Element != "thunder" {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "maidholiday.heavyDamage", Name: "女仆的疗养日", Target: "self", DurationMS: 5000,
		HeavyDamage: heavyDamagePercent / 100.0,
	})
}
