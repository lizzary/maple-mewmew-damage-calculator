package herbharvest

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "cast" || sig.Slot != ctx.Slot() || sig.Action != combat.E {
		return
	}
	ctx.Heal(combat.Heal{Name: "药草大丰收", RecipientHPFraction: maxHPHealPercent / 100.0})
	ctx.Buff(combat.Buff{
		Key: "herbharvest.critDamage", Name: "药草大丰收", Target: "team", DurationMS: 15000,
		CritDamage: critDamagePercent / 100.0,
	})
}
