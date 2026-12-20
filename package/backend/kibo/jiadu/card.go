package jiadu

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
		for _, element := range []string{"fire", "thunder", "wind", "wood", "water", "ice", "earth", "light", "dark"} {
			reduction := furReductionPercent / 100.0
			if element == "fire" || element == "thunder" {
				reduction = -furWeaknessPercent / 100.0
			}
			ctx.Buff(combat.Buff{Key: "kibo.fur." + element, Name: "厚实毛发", Target: "self", KiboOnly: true, Element: element, Reduction: reduction})
		}
	case "kibo":
		defense := combat.ScalePercent(baseDefensePercent, extraDefensePer100DefensePercent[c.tier], extraDefenseCapPercent[c.tier], ctx.KiboBaseStats().Defense/100)
		ctx.Buff(combat.Buff{Key: "jiadu.defense", Name: "援护之域", Target: "team", Defense: defense, DurationMS: durationMS})
		ctx.AddMarks("earth", earthMarks)
	}
}
