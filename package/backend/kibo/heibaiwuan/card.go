package heibaiwuan

import "maple/combat"

type card struct{ critDamage float64 }

func newCard(level int) combat.Attachment {
	// 500558019 的公式 2074 先加基础值再封顶，按吃满计算时直接取总上限。
	return card{critDamage: critDamageCapPercent[level-1] / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	// 510131701 和 500558019 均为 combineType 3。各自跨槽唯一，领域按后一次施放刷新。
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "heibaiwuan.crit", Name: "幽火", Target: "team", Unique: true, CritRate: teamCritRatePercent / 100.0})
	case "kibo":
		ctx.Buff(combat.Buff{Key: "heibaiwuan.domain", Name: "摄灵领域", Target: "team", Unique: true, CritDamage: c.critDamage, DurationMS: 16000})
		ctx.AddMarks("dark", 1)
	}
}
