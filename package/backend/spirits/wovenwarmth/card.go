package wovenwarmth

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 训练木桩不会攻击角色，因此当前训练轴不会触发该受击被动。
	if sig.Kind == "damageTaken" && sig.TargetSlot == ctx.Slot() && sig.Damage > 0 {
		ctx.Buff(combat.Buff{Key: "wovenwarmth.defense", Name: "编织温暖", Target: "self", Defense: defensePercent / 100.0, HealingReceived: healingReceivedPercent / 100.0, DurationMS: 8000})
	}
}
