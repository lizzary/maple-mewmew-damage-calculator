package laji

import "maple/combat"

type card struct{ tier int }

func newCard(level int) combat.Attachment {
	return card{tier: level - 1}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "markGain":
		if sig.Count > 0 {
			ctx.RestoreKiboEnergy(float64(sig.Count)*markEnergy, 0)
		}
	case "hit":
		if sig.Slot == ctx.Slot() && sig.Kibo && sig.Action == combat.Kibo && sig.KiboContact == 1 && sig.Damage > 0 {
			vulnerability := combat.ScalePercent(baseFireVulnerabilityPercent, extraFireVulnerabilityPer100OverlimitPercent[c.tier], extraFireVulnerabilityCapPercent[c.tier], ctx.KiboBaseStats().Overlimit/100)
			ctx.Buff(combat.Buff{Key: "laji.fire", Name: "燃尽了", Target: "enemy", Element: "fire",
				Vulnerability: vulnerability, DurationMS: durationMS})
		}
	}
}
