package heibaiwuan

import "maple/combat"

type card struct{ critDamage float64 }

func newCard(level int) combat.Attachment {
	return card{critDamage: (baseCritDamagePercent + extraCritDamageCap[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "heibaiwuan.crit", Name: "幽火", Target: "team", CritRate: teamCritRatePercent / 100.0})
	case "kibo":
		ctx.Buff(combat.Buff{Key: "heibaiwuan.domain", Name: "摄灵领域", Target: "team", CritDamage: c.critDamage, DurationMS: 16000})
		ctx.AddMarks("dark", 1)
	}
}
