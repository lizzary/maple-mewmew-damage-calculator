package buqubunao

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot == ctx.Slot() && (sig.Kind == "equip" || sig.Kind == "kiboHP") {
		if ctx.KiboHPFraction() >= hpThresholdPercent/100.0 {
			ctx.RemoveBuff(key)
		} else if !ctx.HasBuff(key) {
			ctx.Buff(combat.Buff{Key: key, Name: name, Target: "self", KiboOnly: true, HealingBonus: healingBonusPercent / 100.0})
		}
	}
}
