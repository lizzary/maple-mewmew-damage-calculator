package lanyinhua

import "maple/combat"

type card struct {
	tier int
	cast int
}

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		combat.BuffPair(ctx, combat.Buff{Key: "lanyinhua.flower", Name: "花灵", Overlimit: flowerOverlimitPercent / 100.0})
		ctx.Buff(combat.Buff{Key: "lanyinhua.critDamage", Name: "花灵", Target: "self", KiboOnly: true,
			CritDamage: flowerCritDamagePercent / 100.0})
	case "kibo":
		// 战斗公式按基础超限强度线性换算，未读取图鉴中的上限。
		windPerStack := (baseWindDamagePercent + extraWindDamagePer100OverlimitPercent[c.tier]*ctx.KiboBaseStats().Overlimit/100) / 100
		c.cast++
		cast := c.cast
		for tick := 1; tick <= ticks; tick++ {
			ctx.After(tick*tickMS, func(ctx combat.Context) {
				if c.cast != cast {
					return
				}
				// 500125001 按受益者累计，同一风场的后续跳和其他风场共用三层。
				ctx.Buff(combat.Buff{Key: "lanyinhua.wind", Name: "飞绒漫舞", Target: "team", TargetSlot: ctx.ActiveMember().Slot(), Element: "wind",
					Unique: true, MaxStacks: maxStacks, Damage: windPerStack, DurationMS: durationMS})
			})
		}
	}
}
