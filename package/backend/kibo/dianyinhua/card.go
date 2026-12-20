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
		// “自身外友方”包括搭档，仅排除这只电音花。
		// 战斗公式按基础超限强度线性换算，未读取图鉴中的上限。
		thunderDamage := (baseThunderDamagePercent + extraThunderDamagePer100OverlimitPercent[c.tier]*ctx.KiboBaseStats().Overlimit/100) / 100
		for slot := 1; slot <= ctx.TeamSize(); slot++ {
			ctx.Buff(combat.Buff{Key: "dianyinhua.thunder", Name: "雷音乐章", Target: "team", TargetSlot: slot,
				PartnerOnly: slot == ctx.Slot(), Element: "thunder", Damage: thunderDamage, DurationMS: durationMS})
		}
		ctx.AddMarks("thunder", thunderMarks)
	}
}
