package gululu

import "maple/combat"

type card struct{ tier int }

func newCard(level int) combat.Attachment {
	return card{tier: level - 1}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "kibo":
		combat.BuffPair(ctx, combat.Buff{Key: "gululu.aura", Name: "幽暗氛围", Element: "dark",
			Damage: darkDamagePercent / 100.0, DurationMS: traitDurationMS})
	case "hit":
		if !sig.Kibo || sig.Action != combat.Kibo || sig.KiboContact != 1 || sig.Damage <= 0 {
			return
		}
		vulnerability := combat.ScalePercent(baseDarkVulnerabilityPercent, extraDarkVulnerabilityPer100AttackPercent[c.tier], extraDarkVulnerabilityCapPercent[c.tier], ctx.KiboBaseStats().Attack/100)
		ctx.Buff(combat.Buff{Key: "gululu.dark", Name: "菇噜噜噜", Target: "enemy", Unique: true, Element: "dark",
			Vulnerability: vulnerability, DurationMS: durationMS})
		ctx.Buff(combat.Buff{Key: "gululu.slow", Name: "菇噜噜噜·减速", Target: "enemy", Unique: true, MoveSpeed: -slowPercent / 100.0, DurationMS: slowDurationMS})
	}
}
