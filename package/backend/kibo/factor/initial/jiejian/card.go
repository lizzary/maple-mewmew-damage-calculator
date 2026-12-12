package jiejian

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == combat.KiboSkill && sig.Slot == ctx.Slot() {
		ctx.RestoreKiboEnergy(0, maxEnergyPercent/100.0)
	}
}
