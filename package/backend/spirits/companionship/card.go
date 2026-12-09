package companionship

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "action" || sig.Slot != ctx.Slot() || sig.Action != combat.E {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "companionship.heavyDamage", Name: "陪伴", Target: "self", DurationMS: 15000,
		HeavyDamage: heavyDamagePercent / 100.0,
	})
}
