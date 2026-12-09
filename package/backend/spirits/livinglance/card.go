package livinglance

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Damage <= 0 || sig.Overlimit || sig.Action != combat.Heavy {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "livinglance.heavyDamage", Name: "此身为枪", Target: "self", DurationMS: 4000,
		HeavyDamage: heavyDamagePercent / 100.0,
	})
}
