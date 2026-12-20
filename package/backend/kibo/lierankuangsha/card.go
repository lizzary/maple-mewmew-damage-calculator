package lierankuangsha

import (
	"slices"

	"maple/combat"
)

const highHeat = "lierankuangsha.highHeat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) Signature(ctx combat.Context, base []combat.KiboHit) (int, []combat.KiboHit) {
	// 起手时选定分支。高热只替换撞击属性，挥击与合击仍为水属性。
	if !ctx.HasBuff(highHeat) {
		return 0, base
	}
	hits := slices.Clone(base)
	hits[1].Element = "fire"
	return combat.FramesMS(highHeatFrames), hits
}

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "battleStart":
		ctx.After(lowHeatMS, func(ctx combat.Context) {
			ctx.Buff(combat.Buff{Key: "lierankuangsha.lowHeat", Name: "蓄力燃烧·低热", Target: "self", KiboOnly: true,
				CritRate: lowHeatPercent / 100.0, DurationMS: highHeatMS - lowHeatMS})
		})
		ctx.After(highHeatMS, func(ctx combat.Context) {
			ctx.Buff(combat.Buff{Key: highHeat, Name: "蓄力燃烧·高热", Target: "self", KiboOnly: true, CritRate: highHeatPercent / 100.0})
		})
	case "kibo":
		if sig.Slot == ctx.Slot() {
			ctx.AddMarks("water", waterMarks)
		}
	}
}
