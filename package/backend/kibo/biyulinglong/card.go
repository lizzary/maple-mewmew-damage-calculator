package biyulinglong

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		const bonus = dragonBloodPercent / 100.0
		ctx.Buff(combat.Buff{Key: "biyulinglong.blood", Name: "龙族血脉", Target: "self", KiboOnly: true, Attack: bonus, Defense: bonus, HPBonus: bonus})
		ctx.Buff(combat.Buff{Key: "biyulinglong.crit", Name: "心眼", Target: "self", KiboOnly: true, CritDamage: critDamagePercent / 100.0})
	case "kibo":
		if ctx.KiboHPFraction() <= hpThresholdPercent/100.0 {
			return
		}
		ctx.Buff(combat.Buff{Key: "biyulinglong.break", Name: "碧灵激流", Target: "self", KiboOnly: true, BreakEfficiency: breakPercent / 100.0, DurationMS: buffDurationMS})
	}
}
