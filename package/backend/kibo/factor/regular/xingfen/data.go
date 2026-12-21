package xingfen

import (
	"fmt"

	"maple/combat"
)

const (
	ID   = "xingfen"
	name = "兴奋"
)

// skillsub_attrup 533028–533030，属性 105。
var Definitions = []combat.Factor{
	grade(ID+"1", "普通", 8.4),
	grade(ID+"2", "优良", 12.6),
	grade(ID+"3", "卓越", 16.8),
}

func grade(id, rarity string, recharge float64) combat.Factor {
	return combat.Factor{
		ID: id, Name: name, Rarity: rarity,
		Description: fmt.Sprintf("自身能量恢复速度提高%g%%。", recharge),
		Values:      map[string]float64{"energyRechargePercent": recharge},
		New:         func() combat.Attachment { return newCard(id, recharge) },
	}
}
