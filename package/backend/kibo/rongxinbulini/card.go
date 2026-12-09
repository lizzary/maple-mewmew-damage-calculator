package rongxinbulini

import (
	"maple/combat"
)

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		ctx.AddMarks("light", 2)
	}
	// 辉瞳与弹跳甜心仅作用于奇波自己的伤害和攻击力。
}
