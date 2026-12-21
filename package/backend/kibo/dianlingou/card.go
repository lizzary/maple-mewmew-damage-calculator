package dianlingou

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		combat.BuffPair(ctx, combat.Buff{Key: "dianlingou.energyBody", Name: "能量体", EnergyRecharge: energyBodyPercent / 100.0})
	case "hit":
		if !sig.Kibo || sig.Action != combat.Kibo || sig.KiboContact != 1 || sig.Damage <= 0 {
			return
		}
		if ctx.ConsumeMarks("thunder", thunderMarksConsumed) > 0 {
			// 500175000 直接赋予共用麻痹状态 600075，木桩没有可被打断的动作。
			ctx.Buff(combat.Buff{Key: "kibo.paralysis", Name: "麻痹", Target: "enemy", Unique: true, Status: combat.ParalyzedTarget, DurationMS: paralysisDurationMS})
		}
	}
}
