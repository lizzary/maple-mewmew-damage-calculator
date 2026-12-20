package leiguanmao

import "maple/combat"

type card struct{ attack float64 }

func newCard(level int) combat.Attachment {
	return card{attack: skillAttackPercent[level-1] / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "leiguanmao.horn", Name: "元素之角", Target: "self", KiboOnly: true, ElementalDamage: elementalPercent / 100.0})
	case "kibo":
		ctx.Buff(combat.Buff{Key: "leiguanmao.attack", Name: "雷冠之力", Target: "self", KiboOnly: true, Attack: c.attack, DurationMS: skillAttackDurationMS})
	}
}
