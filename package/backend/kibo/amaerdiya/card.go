package amaerdiya

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	tier  int
	waves factor.Stacks
}

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if factor.OwnDamage(ctx, sig) {
		n := c.waves.Add(ctx.Now(), waveCapPercent/wavePercent, waveDurationMS)
		ctx.Buff(combat.Buff{Key: "amaerdiya.waves", Name: "层浪", Target: "team", OwnerElement: "water", AlternateOwnerElement: "light", Damage: n * wavePercent / 100, DurationMS: waveDurationMS})
		return
	}
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	damage := combat.ScalePercent(baseDamagePercent, extraDamagePer1000HPPercent[c.tier], extraDamageCap[c.tier], ctx.KiboBaseStats().HP/1000)
	for _, element := range []string{"water", "light"} {
		ctx.Buff(combat.Buff{Key: "amaerdiya.spring." + element, Name: "辉光甘泉", Target: "team", Element: element, Damage: damage, DurationMS: durationMS})
	}
	ctx.Heal(combat.Heal{Name: "辉光甘泉", Action: combat.Kibo, IncludeKibo: true, Amount: ctx.KiboStats().HP * healKiboMaxHPPercent[c.tier] / 100})
	// 远古血脉的裂伤与中毒免疫在木桩战中没有触发来源。
}
