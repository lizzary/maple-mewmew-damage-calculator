package dianlingou

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		public.EnergyBody(ctx)
	case "kibo":
		if ctx.ConsumeMarks("thunder", thunderMarksConsumed) > 0 {
			// 十层触电直接触发麻痹；木桩没有可被打断的动作。
			ctx.Buff(combat.Buff{Key: "dianlingou.paralysis", Name: "麻痹", Target: "enemy", Status: combat.ParalyzedTarget, DurationMS: paralysisDurationMS})
		}
	}
}
