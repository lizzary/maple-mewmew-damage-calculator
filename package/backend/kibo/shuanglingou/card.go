package shuanglingou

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
		ctx.Buff(combat.Buff{Key: "shuanglingou.ice", Name: "霜灵寒域", Target: "enemy", Element: "ice",
			Vulnerability: iceVulnerabilityPercent / 100.0, DurationMS: durationMS})
		ctx.AddMarks("ice", 1)
	}
}
