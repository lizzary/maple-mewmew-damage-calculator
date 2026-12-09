package zuanshanxi

import "maple/combat"

type card struct{ defense float64 }

func newCard(skillLevel int) combat.Attachment {
	return card{defense: (baseDefensePercent + extraDefenseCap[skillLevel-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "zuanshanxi.defense", Name: "钻山猛击", Target: "team", Defense: c.defense, DurationMS: 16000})
	ctx.Buff(combat.Buff{Key: "zuanshanxi.taunt", Name: "钻山猛击·嘲讽", Target: "enemy", DurationMS: 8000})
	// 积层角质仅减少奇波在高生命时受到的伤害。
}
