package dianyinhua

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
		combat.BuffPair(ctx, combat.Buff{Key: "dianyinhua.flower", Name: "花灵", Overlimit: flowerOverlimitPercent / 100.0})
		ctx.Buff(combat.Buff{Key: "dianyinhua.critDamage", Name: "花灵", Target: "self", KiboOnly: true,
			CritDamage: flowerCritDamagePercent / 100.0})
	case "kibo":
		// 500166005 排除本只电音花，500166010 在每个接收者身上独立合层。
		// 战斗公式按基础超限强度线性换算，未读取图鉴中的上限。
		thunderDamage := (baseThunderDamagePercent + extraThunderDamagePer100OverlimitPercent[c.tier]*ctx.KiboBaseStats().Overlimit/100) / 100
		bonus := combat.Buff{Key: "dianyinhua.thunder", Name: "雷音乐章", Target: "team", Unique: true, MaxStacks: maxStacks,
			PartnerOnly: true, Element: "thunder", Damage: thunderDamage, DurationMS: durationMS}
		ctx.Buff(bonus)
		bonus.Key += ".kibo"
		bonus.PartnerOnly, bonus.KiboOnly = false, true
		for slot := 1; slot <= ctx.TeamSize(); slot++ {
			if slot != ctx.Slot() {
				bonus.TargetSlot = slot
				ctx.Buff(bonus)
			}
		}
		ctx.AddMarks("thunder", thunderMarks)
	}
}
