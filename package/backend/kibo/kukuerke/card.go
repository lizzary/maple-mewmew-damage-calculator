package kukuerke

import (
	"maple/combat"
)

type card struct{}

func newCard(int) combat.Attachment { return card{} }

// 风舞和钢尾需要奇波自己命中或暴击；聚能花纹只回复奇波自己的能量。
func (card) OnEvent(combat.Context, combat.Signal) {}
