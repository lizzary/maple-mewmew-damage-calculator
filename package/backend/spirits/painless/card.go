package painless

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "heal" && sig.Slot == ctx.Slot() && sig.Action == combat.Q && sig.TargetSlot > 0 {
		ctx.Buff(combat.Buff{Key: "painless.attack", Name: "一点都不痛", Target: "team", TargetSlot: sig.TargetSlot, Attack: attackPercent / 100.0, DurationMS: 20000})
	}
}
