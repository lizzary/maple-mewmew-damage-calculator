package farmingtime

import "maple/combat"

const shieldPercent = 6.5 // 定弦 0，按携带者最大生命计算。

// 客户端 3217420，灵子 10216。HPBonus 为生命加成的小数值。
var levels = map[int]combat.Stats{
	1:   {Attack: 53, Defense: 12, HP: 314, HPBonus: 0.0315},
	10:  {Attack: 89, Defense: 20, HP: 524, HPBonus: 0.0494},
	20:  {Attack: 128, Defense: 29, HP: 758, HPBonus: 0.0672},
	30:  {Attack: 168, Defense: 38, HP: 992, HPBonus: 0.0851},
	40:  {Attack: 208, Defense: 47, HP: 1225, HPBonus: 0.1029},
	50:  {Attack: 247, Defense: 56, HP: 1459, HPBonus: 0.1208},
	60:  {Attack: 287, Defense: 64, HP: 1693, HPBonus: 0.1386},
	70:  {Attack: 326, Defense: 73, HP: 1927, HPBonus: 0.1565},
	80:  {Attack: 366, Defense: 82, HP: 2160, HPBonus: 0.1743},
	90:  {Attack: 405, Defense: 91, HP: 2394, HPBonus: 0.1922},
	100: {Attack: 445, Defense: 100, HP: 2628, HPBonus: 0.21},
}

var Definition = combat.Gear{
	ID: "farmingtime", Name: "耕种之时", Rarity: "紫色",
	Levels: levels,
	Skills: map[string][]float64{"shieldPercent": {shieldPercent}},
	New:    func(combat.GearBuild) (combat.Attachment, error) { return card{}, nil },
}
