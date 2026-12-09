package dulutraining

import "maple/combat"

type card struct{ readyAt int }

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "healingCast" || sig.Slot != ctx.Slot() || ctx.Now() < c.readyAt {
		return
	}
	c.readyAt = ctx.Now() + 6000
	ctx.RestoreEnergy(energy)
}
