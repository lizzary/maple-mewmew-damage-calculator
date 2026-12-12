package laji

import "maple/combat"

type card struct{ vulnerability float64 }

func newCard(level int) combat.Attachment {
	return card{vulnerability: (baseFireVulnerabilityPercent + extraFireVulnerabilityCapPercent[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "markGain":
		ctx.RestoreKiboEnergy(float64(sig.Count)*kiboEnergyPerMarkGain, 0)
	case "kibo":
		if sig.Slot == ctx.Slot() {
			ctx.Buff(combat.Buff{Key: "laji.fire", Name: "燃尽了", Target: "enemy", Element: "fire",
				Vulnerability: c.vulnerability, DurationMS: durationMS})
		}
	}
}
