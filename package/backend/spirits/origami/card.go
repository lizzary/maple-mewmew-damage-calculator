package origami

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "cast" || sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Action {
	case combat.Light, combat.Heavy, combat.E, combat.Q:
		ctx.Buff(combat.Buff{
			Key: "origami." + string(sig.Action), Name: "折纸寄情·扇底风", Target: "self",
			DurationMS: 20000, Element: "wind", Damage: windDamagePercent / 100.0,
		})
	}
}
