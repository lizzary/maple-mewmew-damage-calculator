package chargetime

import "maple/combat"

type card struct{}

func (*card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "action":
		if sig.Action == combat.Entry {
			ctx.Buff(combat.Buff{
				Key: "chargetime.break", Name: "充能时间·重击破韧", Target: "self",
				DurationMS: breakDurationMS, Action: combat.Heavy, BreakEfficiency: heavyBreakPercent / 100.0,
			})
		}
	case "markConsume":
		if sig.Element == "water" || sig.Element == "wood" {
			ctx.Buff(combat.Buff{
				Key: "chargetime.heavy", Name: "充能时间·全队重击", Target: "team",
				DurationMS: damageDurationMS, HeavyDamage: heavyDamagePercent / 100.0,
			})
		}
	}
}
