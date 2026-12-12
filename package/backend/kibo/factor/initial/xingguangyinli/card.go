package xingguangyinli

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "self", KiboOnly: true, EnergyRecharge: energyRechargePercent / 100.0, DurationMS: durationMS})
	}
}
