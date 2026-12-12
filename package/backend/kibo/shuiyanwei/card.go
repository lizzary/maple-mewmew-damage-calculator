package shuiyanwei

import "maple/combat"

type card struct{ defense float64 }

func newCard(level int) combat.Attachment {
	return card{defense: (baseDefensePercent + extraDefenseCapPercent[level-1]) / 100}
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
		ctx.Buff(combat.Buff{Key: "shuiyanwei.taunt", Name: "水波奔涌·嘲讽", Target: "enemy", DurationMS: tauntDurationMS})
		ctx.Buff(combat.Buff{Key: "shuiyanwei.defense", Name: "水波奔涌", Target: "team", OwnerElement: "water",
			Defense: c.defense, DurationMS: durationMS})
		ctx.AddMarks("water", 1)
	}
}
