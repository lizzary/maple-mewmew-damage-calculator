package tingyushou

import "maple/combat"

type card struct{ debuffed bool }

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "tingyushou.affinity", Name: "元素亲和", Target: "self", KiboOnly: true,
			ElementalDamage: affinityPercent / 100.0, Reduction: affinityPercent / 100.0})
	case "kibo":
		c.debuffed = false
		ctx.AddMarks("thunder", 1)
	case "hit":
		if !sig.Kibo || sig.Action != combat.Kibo || sig.Damage <= 0 || c.debuffed {
			return
		}
		c.debuffed = true
		ctx.Buff(combat.Buff{Key: "tingyushou.vulnerability", Name: "受到伤害提高·大", Target: "enemy", Unique: true,
			Vulnerability: vulnerabilityPercent / 100.0, DurationMS: durationMS})
	}
}
