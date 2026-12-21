package amaerdiya

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct{ tier int }

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if factor.OwnDamage(ctx, sig) {
		// 510160702/703 按受益者的水、光属性分别检查，双属性可同时获得两组层数。
		for _, element := range []string{"water", "light"} {
			ctx.Buff(combat.Buff{Key: "amaerdiya.waves." + element, Name: "层浪", Target: "team", OwnerElement: element,
				Unique: true, MaxStacks: waveCapPercent / wavePercent, Damage: wavePercent / 100.0, DurationMS: waveDurationMS})
		}
		return
	}
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	damage := combat.ScalePercent(baseDamagePercent, extraDamagePer1000HPPercent[c.tier], extraDamageCap[c.tier], ctx.KiboBaseStats().HP/1000)
	for _, element := range []string{"water", "light"} {
		ctx.Buff(combat.Buff{Key: "amaerdiya.spring." + element, Name: "辉光甘泉", Target: "team", Unique: true, Element: element, Damage: damage, DurationMS: durationMS})
	}
	ctx.Heal(combat.Heal{Name: "辉光甘泉", Action: combat.Kibo, IncludeKibo: true, Amount: ctx.KiboStats().HP * healKiboMaxHPPercent[c.tier] / 100})
	// 远古血脉的裂伤与中毒免疫在木桩战中没有触发来源。
}
