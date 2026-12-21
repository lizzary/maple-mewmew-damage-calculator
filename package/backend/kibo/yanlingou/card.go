package yanlingou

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
	case "equip":
		combat.BuffPair(ctx, combat.Buff{Key: "yanlingou.energyBody", Name: "能量体", EnergyRecharge: energyBodyPercent / 100.0})
	case "kibo":
		fireDamage := combat.ScalePercent(baseFireDamagePercent, extraFireDamagePer100OverlimitPercent[c.tier], extraFireDamageCapPercent[c.tier], ctx.KiboBaseStats().Overlimit/100)
		ctx.Buff(combat.Buff{Key: "yanlingou.fire", Name: "灼焰火环", Target: "team", Unique: true, Element: "fire",
			Damage: fireDamage, DurationMS: durationMS})
	}
}
