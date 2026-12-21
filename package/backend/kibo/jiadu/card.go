package jiadu

import "maple/combat"

type card struct{ tier, fieldUntil int }

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "enterField" && ctx.Now() < c.fieldUntil {
		c.protect(ctx)
		return
	}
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
		c.fieldUntil = ctx.Now() + durationMS
		c.protect(ctx)
		ctx.AddMarks("earth", earthMarks)
	}
}

func (c *card) protect(ctx combat.Context) {
	// 500134021 接触在场角色和奇波。500134003 阻止重复施加，离场仍保留原期限。
	const key = "jiadu.defense"
	receiver := ctx.ActiveMember()
	if receiver.HasBuff(key) {
		return
	}
	defense := combat.ScalePercent(baseDefensePercent, extraDefensePer100DefensePercent[c.tier], extraDefenseCapPercent[c.tier], ctx.KiboBaseStats().Defense/100)
	ctx.Buff(combat.Buff{Key: key, Name: "援护之域", Target: "team", TargetSlot: receiver.Slot(), Unique: true, Defense: defense, DurationMS: durationMS})
}
