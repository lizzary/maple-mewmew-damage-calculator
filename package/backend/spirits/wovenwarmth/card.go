package wovenwarmth

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 训练木桩不会攻击角色，因此当前训练轴不会触发该受击被动。
	if sig.Kind == "damageTaken" && sig.TargetSlot == ctx.Slot() && sig.Damage > 0 {
		ctx.Buff(combat.Buff{Key: "wovenwarmth.defense", Name: "编织温暖", Target: "self", Defense: defensePercent[c.grade] / 100, HealingReceived: healingReceivedPercent[c.grade] / 100, DurationMS: 8000})
	}
}
