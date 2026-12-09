package amaerdiya

import "maple/combat"

type card struct{ damage float64 }

func newCard(skillLevel int) combat.Attachment {
	return card{damage: (baseDamagePercent + extraDamageCap[skillLevel-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	for _, element := range []string{"water", "light"} {
		ctx.Buff(combat.Buff{Key: "amaerdiya.spring." + element, Name: "辉光甘泉", Target: "team", Element: element, Damage: c.damage, DurationMS: 16000})
	}
	// 治疗基于奇波生命上限，本阶段只记录治疗时点与受益者。
	ctx.Heal(combat.Heal{Name: "辉光甘泉", Action: combat.Kibo, Amount: combat.Missing})
	// 层浪需要奇波自身命中；远古血脉的裂伤与中毒免疫在木桩战中没有触发来源。
}
