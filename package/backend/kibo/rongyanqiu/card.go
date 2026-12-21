package rongyanqiu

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
	case "equip":
		// 木桩不攻击奇波，燃火外壳的受击燃烧不触发。
		ctx.Buff(combat.Buff{Key: "rongyanqiu.shell", Name: "燃火外壳", Target: "self", KiboOnly: true,
			Defense: kiboDefensePercent / 100.0})
	case "kibo":
		defense := combat.ScalePercent(baseDefensePercent, extraDefensePer100DefensePercent[c.tier], extraDefenseCapPercent[c.tier], ctx.KiboBaseStats().Defense/100)
		ctx.Buff(combat.Buff{Key: "rongyanqiu.defense", Name: "炽火陨星", Target: "team", Unique: true,
			Defense: defense, DurationMS: durationMS})
	}
}
