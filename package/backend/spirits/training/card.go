package training

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19010101/6 需要地、光伤害标签 33/38；光超限附加的 996 真伤无 38。
	if sig.Slot != ctx.Slot() || sig.Kind != "hit" || sig.Kibo || sig.True || sig.Damage <= 0 {
		return
	}
	switch sig.Element {
	case "earth":
		ctx.Buff(combat.Buff{
			Key: "training.light", Name: "修行中·光属性伤害", Target: "self", Element: "light",
			Damage: lightDamagePercent[c.grade] / 100, DurationMS: 5000,
		})
	case "light":
		ctx.Buff(combat.Buff{
			Key: "training.heavy", Name: "修行中·重击伤害", Target: "self",
			HeavyDamage: heavyDamagePercent[c.grade] / 100, DurationMS: 5000,
		})
	}
}
