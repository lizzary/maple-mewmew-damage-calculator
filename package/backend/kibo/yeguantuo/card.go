package yeguantuo

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		for _, element := range []string{"fire", "thunder", "wind", "wood", "water", "ice", "earth", "light", "dark"} {
			reduction := furReductionPercent / 100.0
			if element == "fire" || element == "thunder" {
				reduction = -furWeaknessPercent / 100.0
			}
			ctx.Buff(combat.Buff{Key: "kibo.fur." + element, Name: "厚实毛发", Target: "self", KiboOnly: true, Element: element, Reduction: reduction})
		}
	case "kibo":
		// 仅受击后回复；木桩不会主动攻击。
		ctx.Buff(combat.Buff{Key: "yeguantuo.taunt", Name: "治愈守护·嘲讽", Target: "enemy", Unique: true, DurationMS: durationMS})
	}
}
