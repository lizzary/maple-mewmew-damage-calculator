package tugofwar

import "maple/combat"

type card struct{ readyAt int }

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "enterField" || sig.Slot != ctx.Slot() || ctx.Now() < c.readyAt {
		return
	}
	c.readyAt = ctx.Now() + 12000
	ctx.Buff(combat.Buff{Key: "tugofwar.attack", Name: "拉锯！战！", Target: "self", Attack: attackPercent / 100.0, DurationMS: 15000})
}
