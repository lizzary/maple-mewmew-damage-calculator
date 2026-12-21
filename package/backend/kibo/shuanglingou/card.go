package shuanglingou

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		combat.BuffPair(ctx, combat.Buff{Key: "shuanglingou.energyBody", Name: "能量体", EnergyRecharge: energyBodyPercent / 100.0})
	case "kibo":
		ctx.AddMarks("ice", 1)
	case "hit":
		if sig.Action != combat.Kibo || sig.KiboContact != 1 || sig.Damage <= 0 {
			return
		}
		ctx.Buff(combat.Buff{Key: "shuanglingou.ice", Name: "霜灵寒域", Target: "enemy", Unique: true, Element: "ice",
			Vulnerability: iceVulnerabilityPercent / 100.0, DurationMS: durationMS})
	}
}
