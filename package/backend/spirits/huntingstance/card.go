package huntingstance

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Damage <= 0 || !sig.Overlimit || (sig.Element != "fire" && sig.Element != "wind") {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "huntingstance.damage", Name: "狩猎姿态", Target: "self", DurationMS: 16000,
		Element: "fire", Damage: fireDamagePercent / 100.0,
	})
}
