package jiaodouxi

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct {
	attack float64
}

func newCard(level int) combat.Attachment {
	return card{attack: (baseAttackPercent + extraAttackCap[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		public.VeteranHunter(ctx)
		if ctx.TargetState().Boss {
			ctx.Buff(combat.Buff{Key: "jiaodouxi.boss", Name: "角斗者", Target: "self", KiboOnly: true, Attack: bossAttackPercent / 100.0})
		}
	case "kibo":
		public.BuffElementPair(ctx, "earth", combat.Buff{Key: "jiaodouxi.attack", Name: "角斗重锤", Attack: c.attack, DurationMS: durationMS})
	}
}
