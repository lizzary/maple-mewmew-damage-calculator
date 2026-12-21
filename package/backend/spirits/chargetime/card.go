package chargetime

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "cast": // 19001101，事件 5、入场型星携技 22。
		if sig.Action == combat.Entry {
			ctx.Buff(combat.Buff{
				Key: "chargetime.break", Name: "充能时间·重击破韧", Target: "self",
				DurationMS: breakDurationMS, Action: combat.Heavy, BreakEfficiency: heavyBreakPercent[c.grade] / 100,
			})
		}
	case combat.BeforeHit:
		// 19001005/7 检查水、木超限伤害标签 307 与 36/34，奇波扣印不算。
		if !sig.Kibo && sig.Damage > 0 && sig.Overlimit && (sig.Element == "water" || sig.Element == "wood") {
			ctx.Buff(combat.Buff{
				Key: "chargetime.heavy", Name: "充能时间·全队重击", Target: "team", PartnerOnly: true, Unique: true,
				DurationMS: damageDurationMS, HeavyDamage: heavyDamagePercent[c.grade] / 100,
			})
		}
	}
}
