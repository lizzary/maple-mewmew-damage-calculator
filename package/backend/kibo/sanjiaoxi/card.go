package sanjiaoxi

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

// 砸地锤击与资深猎手只作用于三角蜥的攻击。
func (card) OnEvent(combat.Context, combat.Signal) {}
