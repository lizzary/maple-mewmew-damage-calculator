package lierankuangsha

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "battleStart":
		// 所有携带者从开战同时计时。高热替换低热，改变奇波撞击属性。
		ctx.After(20000, func(ctx combat.Context) {
			ctx.Buff(combat.Buff{Key: "lierankuangsha.heat", Name: "蓄力燃烧·低热", Target: "self", KiboOnly: true, CritRate: lowHeatPercent / 100.0, DurationMS: 20000})
		})
		ctx.After(40000, func(ctx combat.Context) {
			ctx.Buff(combat.Buff{Key: "lierankuangsha.heat", Name: "蓄力燃烧·高热", Target: "self", KiboOnly: true, CritRate: highHeatPercent / 100.0})
		})
	case "kibo":
		if sig.Slot == ctx.Slot() {
			ctx.AddMarks("water", 1)
		}
	}
}
