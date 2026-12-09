package observation

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "heal" || sig.Slot != ctx.Slot() || sig.TargetSlot <= 0 {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "observation.attack", Name: "暗中观察", Target: "team", DurationMS: 8000,
		TargetSlot: sig.TargetSlot, Attack: attackPercent / 100.0,
	})
}
