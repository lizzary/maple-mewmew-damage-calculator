package climbingcub

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "shield" && sig.TargetSlot == ctx.Slot() && ctx.Active() {
		ctx.Buff(combat.Buff{Key: "climbingcub.attack", Name: "攀高的幼崽", Target: "team", Attack: attackPercent / 100.0, DurationMS: 20000})
	}
}
