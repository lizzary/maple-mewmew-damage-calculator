package shuiyanwei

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
		ctx.Buff(combat.Buff{Key: "shuiyanwei.armor", Name: "岩甲", Target: "self", KiboOnly: true,
			Defense: kiboDefensePercent / 100.0})
	case "kibo":
		defense := combat.ScalePercent(baseDefensePercent, extraDefensePer100DefensePercent[c.tier], extraDefenseCapPercent[c.tier], ctx.KiboBaseStats().Defense/100)
		ctx.Buff(combat.Buff{Key: "shuiyanwei.defense", Name: "水波奔涌", Target: "team", Unique: true, OwnerElement: "water",
			Defense: defense, DurationMS: durationMS})
		ctx.AddMarks("water", 1)
	case "hit":
		if sig.Kibo && sig.Action == combat.Kibo && sig.KiboContact == 1 && sig.Damage > 0 {
			ctx.Buff(combat.Buff{Key: "shuiyanwei.taunt", Name: "水波奔涌·嘲讽", Target: "enemy", Unique: true, DurationMS: tauntDurationMS})
		}
	}
}
