package xiaomianfu

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct {
	attack float64
	curse  public.HitDOT
}

func newCard(level int) combat.Attachment {
	return &card{curse: public.HitDOT{Key: "xiaomianfu.curse", Name: "强酸体液·诅咒", Chance: curseChancePercent / 100.0, DurationMS: curseDurationMS, Seed: 500181}, attack: (baseAttackPercent + extraAttackCapPercent[level-1]) / 100}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	c.curse.OnEvent(ctx, sig)
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "xiaomianfu.attack", Name: "汹涌音波", Target: "team", OwnerElement: "dark",
		Attack: c.attack, DurationMS: durationMS})
	ctx.AddMarks("dark", darkMarks)
}
