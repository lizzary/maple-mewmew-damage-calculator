package heibaiwuan

import "maple/combat"

type card struct{ tier int }

func newCard(level int) combat.Attachment { return card{tier: level - 1} }

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "heibaiwuan.crit", Name: "幽火", Target: "team", Unique: true, CritRate: teamCritRatePercent / 100.0})
	case "kibo":
		ctx.Buff(combat.Buff{Key: "heibaiwuan.domain", Name: "摄灵领域", Target: "team", Unique: true, CritDamage: combat.ScalePercent(baseCritDamagePercent, perUnit[c.tier], critDamageCapPercent[c.tier], ctx.KiboBaseStats().CritRate/0.1), DurationMS: buffDurationMS})
		ctx.AddMarks("dark", 1)
	}
}
