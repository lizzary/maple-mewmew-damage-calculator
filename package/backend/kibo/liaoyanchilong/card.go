package liaoyanchilong

import "maple/combat"

type card struct {
	critRate, critDamage float64
	remaining            int
}

func newCard(level int) combat.Attachment {
	return &card{critRate: critRatePercent[level-1] / 100, critDamage: critDamagePercent[level-1] / 100}
}

func (c *card) dragonFlame(ctx combat.Context) {
	const key = "liaoyanchilong.flame"
	if c.remaining == 0 {
		ctx.RemoveBuff(key)
		return
	}
	ctx.Buff(combat.Buff{Key: key, Name: "龙炎", Target: "self", KiboOnly: true, Action: combat.Kibo, Damage: float64(c.remaining) / 100})
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 开战信号的槽位是首发主控，后台奇波也要初始化龙炎。
	if sig.Kind == "battleStart" {
		c.remaining = specialDamagePercent
		c.dragonFlame(ctx)
		return
	}
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		const bonus = dragonBloodPercent / 100.0
		ctx.Buff(combat.Buff{Key: "liaoyanchilong.blood", Name: "龙族血脉", Target: "self", KiboOnly: true, Attack: bonus, Defense: bonus, HPBonus: bonus})
	case "kibo":
		combat.BuffElementPair(ctx, "fire", combat.Buff{Key: "liaoyanchilong.crit", Name: "燎焰", CritRate: c.critRate, CritDamage: c.critDamage, DurationMS: buffDurationMS})
	case combat.KiboEnd:
		if c.remaining > 0 {
			c.remaining = max(0, c.remaining-specialLossPerCastPercent)
			c.dragonFlame(ctx)
		}
	}
}
