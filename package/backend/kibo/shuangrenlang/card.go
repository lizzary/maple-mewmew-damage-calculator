package shuangrenlang

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "battleStart" {
		ctx.Buff(combat.Buff{Key: "shuangrenlang.firstFang", Name: "先制之牙", Target: "self", KiboOnly: true,
			DefensePenetration: firstFangPercent / 100.0, DurationMS: firstFangDurationMS})
	}
}
