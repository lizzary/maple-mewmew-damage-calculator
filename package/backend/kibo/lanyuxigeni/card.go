package lanyuxigeni

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "lanyuxigeni.break", Name: "羽舞旋击", Target: "self", KiboOnly: true,
		BreakEfficiency: breakEfficiencyPercent / 100.0, DurationMS: durationMS})

	// 510130802 给全体角色和奇波叠加水伤，队内共享十层，持续到战斗结束。
	const maxStacks = maxWaterDamagePercentBonus / waterDamagePerStackPercent
	ctx.Buff(combat.Buff{Key: "lanyuxigeni.splash", Name: "水花四溅", Target: "team", Element: "water",
		Unique: true, MaxStacks: maxStacks, Damage: waterDamagePerStackPercent / 100.0})
}
