package huangyuaerbi

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		// 聪慧眼神按每次特技的触发期望计算，仅修饰奇波特技。
		ctx.Buff(combat.Buff{Key: "huangyuaerbi.wisdom", Name: "聪慧眼神", Target: "self", KiboOnly: true,
			Action: combat.Kibo, Damage: wisdomChancePercent * wisdomSkillDamagePercent / 10000.0})
	case "kibo":
		ctx.Buff(combat.Buff{Key: "huangyuaerbi.light", Name: "灵光狂闪", Target: "self",
			Element: "light", Damage: lightDamagePercent / 100.0, DurationMS: durationMS})
		public.BuffPair(ctx, combat.Buff{Key: "huangyuaerbi.crit", Name: "灵光狂闪",
			CritDamage: critDamagePercent / 100.0, DurationMS: durationMS})
	}
}
