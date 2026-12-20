package lilidawang

import "maple/combat"

type card struct{ tier int }

func newCard(level int) combat.Attachment {
	// 角色能量上限为 100，百分数的数值即恢复点数。
	return card{tier: level - 1}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	combat.BuffPair(ctx, combat.Buff{Key: "lilidawang.crit", Name: "振奋谷粒", CritRate: critRatePercent / 100.0, DurationMS: traitDurationMS})
	ctx.Heal(combat.Heal{Name: "振奋谷粒", Kibo: true, IncludeKibo: true, TargetSlot: ctx.Slot(), RecipientHPFraction: traitHealMaxHPPercent / 100.0})

	// 没有拾取指令，按成熟时的主控一次拾取全部麦种。
	ctx.After(ripenMS, func(ctx combat.Context) {
		recipient := ctx.ActiveMember()
		for range seeds {
			// 仅给拾取者固定回复，不受其回能增幅影响。
			recipient.RestoreFixedEnergy(ripeEnergyPercent[c.tier])
			ctx.Heal(combat.Heal{Name: "播种季节", Action: combat.Kibo, TargetSlot: recipient.Slot(), Amount: ctx.KiboStats().HP * ripeHealMaxHPPercent[c.tier] / 100})
		}
	})
}
