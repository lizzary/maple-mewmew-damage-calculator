package mokongqiu

import "maple/combat"

type card struct{ overlimit float64 }

func newCard(skillLevel int) combat.Attachment {
	return card{overlimit: (baseOverlimitPercent + extraOverlimitCap[skillLevel-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Heal(combat.Heal{Name: "摩空速运", Action: combat.Kibo, Amount: combat.Missing})
	ctx.Buff(combat.Buff{Key: "mokongqiu.overlimit", Name: "摩空速运", Target: "team", Overlimit: c.overlimit, DurationMS: 16000})
	ctx.Buff(combat.Buff{Key: "mokongqiu.windPressure", Name: "风压", Target: "self", Element: "wind", Damage: windDamagePercent / 100.0, DurationMS: 8000})
}
