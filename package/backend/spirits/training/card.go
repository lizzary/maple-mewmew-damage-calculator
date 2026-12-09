package training

import "maple/combat"

type card struct{}

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || sig.Kind != "hit" || sig.Damage <= 0 {
		return
	}
	switch sig.Element {
	case "earth":
		ctx.Buff(combat.Buff{
			Key: "training.light", Name: "修行中·光属性伤害", Target: "self", Element: "light",
			Damage: lightDamagePercent / 100.0, DurationMS: 5000,
		})
	case "light":
		ctx.Buff(combat.Buff{
			Key: "training.heavy", Name: "修行中·重击伤害", Target: "self",
			HeavyDamage: heavyDamagePercent / 100.0, DurationMS: 5000,
		})
	}
}
