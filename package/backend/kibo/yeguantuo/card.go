package yeguantuo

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
		public.ThickFur(ctx)
	case "kibo":
		// 仅受击后回复；木桩不会主动攻击。
		ctx.Buff(combat.Buff{Key: "yeguantuo.taunt", Name: "治愈守护·嘲讽", Target: "enemy", DurationMS: durationMS})
	}
}
