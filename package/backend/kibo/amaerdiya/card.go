package amaerdiya

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	damage float64
	waves  factor.Stacks
}

func newCard(skillLevel int) combat.Attachment {
	return &card{damage: (baseDamagePercent + extraDamageCap[skillLevel-1]) / 100}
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
	for _, element := range []string{"water", "light"} {
		ctx.Buff(combat.Buff{Key: "amaerdiya.spring." + element, Name: "辉光甘泉", Target: "team", Element: element, Damage: c.damage, DurationMS: 16000})
	}
	// 治疗基于奇波生命上限，本阶段只记录治疗时点与受益者。
	ctx.Heal(combat.Heal{Name: "辉光甘泉", Action: combat.Kibo, Amount: combat.Missing})
	// 远古血脉的裂伤与中毒免疫在木桩战中没有触发来源。
}
