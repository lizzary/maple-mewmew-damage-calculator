package zuanshanxi

import "maple/combat"

type card struct{ tier int }

func newCard(level int) combat.Attachment {
	return card{tier: level - 1}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip", "kiboHP":
		const key = "zuanshanxi.armor"
		if ctx.KiboHPFraction() <= hpThresholdPercent/100.0 {
			ctx.RemoveBuff(key)
		} else if !ctx.HasBuff(key) {
			ctx.Buff(combat.Buff{Key: key, Name: "积层角质", Target: "self", KiboOnly: true, Reduction: reductionPercent / 100.0})
		}
	case "kibo":
		defense := combat.ScalePercent(baseDefensePercent, defensePer1000HPPercent[c.tier], extraDefenseCap[c.tier], ctx.KiboBaseStats().HP/1000)
		ctx.Buff(combat.Buff{Key: "zuanshanxi.defense", Name: "钻山猛击", Target: "team", Unique: true, Defense: defense, DurationMS: defenseDurationMS})
		ctx.Buff(combat.Buff{Key: "zuanshanxi.taunt", Name: "钻山猛击·嘲讽", Target: "enemy", Unique: true, DurationMS: tauntDurationMS})
	}
}
