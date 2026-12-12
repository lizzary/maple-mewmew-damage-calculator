package yanzhuojiaoyang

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
		public.ElementalHorn(ctx)
	case "kibo":
		// 超限攻击不计伤害；自身强化不以消耗成功为条件。
		ctx.ConsumeMarks("fire", fireMarksConsumed)
		ctx.Buff(combat.Buff{Key: "yanzhuojiaoyang.overlimit", Name: "爆炎踏击", Target: "self", KiboOnly: true,
			Overlimit: kiboOverlimitPercent / 100.0, DurationMS: durationMS})
	}
}
