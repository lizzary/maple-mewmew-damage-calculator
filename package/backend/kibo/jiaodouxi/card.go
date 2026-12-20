package jiaodouxi

import "maple/combat"

type card struct {
	tier int
}

func newCard(level int) combat.Attachment { return card{tier: level - 1} }

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "kibo.hunter", Name: "资深猎手", Target: "self", KiboOnly: true, Requires: combat.BrokenTarget, Attack: hunterAttackPercent / 100.0})
		if ctx.TargetState().Boss {
			ctx.Buff(combat.Buff{Key: "jiaodouxi.boss", Name: "角斗者", Target: "self", KiboOnly: true, Attack: bossAttackPercent / 100.0})
		}
	case "kibo":
		combat.BuffElementPair(ctx, "earth", combat.Buff{Key: "jiaodouxi.attack", Name: "角斗重锤", Attack: combat.ScalePercent(baseAttackPercent, perUnit[c.tier], extraAttackCap[c.tier], ctx.KiboBaseStats().Attack/100), DurationMS: durationMS})
	}
}
