package youxian

import (
	"fmt"

	"maple/combat"
)

const (
	ID   = "youxian"
	name = "悠闲"
)

// skillsub_attrup 533088–533090，属性 105 和 1005。
var Definitions = []combat.Factor{
	grade(ID+"1", "普通", 4, 1.1),
	grade(ID+"2", "优良", 6, 1.7),
	grade(ID+"3", "卓越", 8, 2.3),
}

func grade(id, rarity string, recharge, hp float64) combat.Factor {
	return combat.Factor{
		ID: id, Name: name, Rarity: rarity,
		Description: fmt.Sprintf("自身能量恢复速度提高%g%%，生命值提高%g%%。", recharge, hp),
		Values:      map[string]float64{"energyRechargePercent": recharge, "hpBonusPercent": hp},
		New:         func() combat.Attachment { return newCard(id, recharge, hp) },
	}
}
