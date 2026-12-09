package sirong

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

// 绒心光线、温暖绒毛与聚能花纹只改变丝绒自己的攻击、伤害和能量。
func (card) OnEvent(combat.Context, combat.Signal) {}
