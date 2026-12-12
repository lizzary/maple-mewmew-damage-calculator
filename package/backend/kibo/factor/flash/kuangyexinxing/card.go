package kuangyexinxing

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "self", KiboOnly: true, Action: combat.Kibo, Damage: signatureDamagePercent / 100.0})
	case "kibo":
		ctx.SetKiboHPFraction(name, ctx.KiboHPFraction()*(1-currentHPCostPercent/100.0))
	}
}
