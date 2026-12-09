package kungfu

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "action" || sig.Slot != ctx.Slot() || sig.Action != combat.E || ctx.Marks("earth") < 2 {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "kungfu.attack", Name: "功夫是这样的！", Target: "team", DurationMS: 12000,
		Attack: teamAttackPercent / 100.0,
	})
}
