package pengpeng

import "maple/combat"

// 公测客户端 3217420 的基础成长面板和定弦 0 技能数据。技能表中 100 表示 100%。
var levels = map[int]combat.Stats{
	1:   {HP: 243, Attack: 50, Defense: 3, Overlimit: 8.232, CritRate: .05, CritDamage: 1.5},
	10:  {HP: 417, Attack: 87, Defense: 12, Overlimit: 20.58, CritRate: .05, CritDamage: 1.5},
	20:  {HP: 615, Attack: 127, Defense: 22, Overlimit: 34.3, CritRate: .05, CritDamage: 1.5},
	30:  {HP: 863, Attack: 177, Defense: 32, Overlimit: 48.02, CritRate: .05, CritDamage: 1.5},
	40:  {HP: 1112, Attack: 228, Defense: 43, Overlimit: 68.6, CritRate: .05, CritDamage: 1.5},
	50:  {HP: 1505, Attack: 308, Defense: 61, Overlimit: 96.04, CritRate: .05, CritDamage: 1.5},
	60:  {HP: 1899, Attack: 389, Defense: 81, Overlimit: 123.48, CritRate: .05, CritDamage: 1.5},
	70:  {HP: 2295, Attack: 470, Defense: 101, Overlimit: 150.92, CritRate: .05, CritDamage: 1.5},
	80:  {HP: 2739, Attack: 560, Defense: 122, Overlimit: 192.08, CritRate: .05, CritDamage: 1.5},
	90:  {HP: 3188, Attack: 651, Defense: 142, Overlimit: 233.24, CritRate: .05, CritDamage: 1.5},
	100: {HP: 3586, Attack: 732, Defense: 162, Overlimit: 274.4, CritRate: .05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":       {367, 404, 440, 477, 514, 551, 587, 624, 661, 697, 734, 771},
	"heavy":       {60, 66, 72, 78, 84, 90, 96, 102, 108, 114, 120, 126},
	"heavyFollow": {170, 187, 204, 221, 238, 255, 272, 289, 306, 323, 340, 357},
	"e":           {165, 182, 198, 215, 231, 248, 264, 281, 297, 314, 330, 347},
	"q":           {750, 825, 900, 975, 1050, 1125, 1200, 1275, 1350, 1425, 1500, 1575},
	"exit":        {120, 132, 144, 156, 168, 180, 192, 204, 216, 228, 240, 252},
	"light1":      {16, 17.6, 19.2, 20.8, 22.4, 24, 25.6, 27.2, 28.8, 30.4, 32, 33.6},
	"light2":      {30, 33, 36, 39, 42, 45, 48, 51, 54, 57, 60, 63},
	"light3":      {30, 33, 36, 39, 42, 45, 48, 51, 54, 57, 60, 63},
	"flurry1":     {6, 6.6, 7.2, 7.8, 8.4, 9, 9.6, 10.2, 10.8, 11.4, 12, 12.6},
	"flurry2":     {25, 27.5, 30, 32.5, 35, 37.5, 40, 42.5, 45, 47.5, 50, 52.5},
	"flurry3":     {25, 27.5, 30, 32.5, 35, 37.5, 40, 42.5, 45, 47.5, 50, 52.5},
	"flurry4":     {25, 27.5, 30, 32.5, 35, 37.5, 40, 42.5, 45, 47.5, 50, 52.5},
	"flurry5":     {50, 55, 60, 65, 70, 75, 80, 85, 90, 95, 100, 105},
	"flurry6":     {160, 176, 192, 208, 224, 240, 256, 272, 288, 304, 320, 336},
}

// CN_PC_3217420 hero 101007, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 60, 8, 5, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 220, 32, 11, 26, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 380, 56, 16, 51, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 560, 80, 21, 89, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 700, 96, 28, 154, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 880, 112, 38, 199, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1080, 136, 44, 263, 7, 5, 7, 5),
	8:  combat.NewAscension(5, 1200, 160, 57, 321, 9, 7, 7, 5),
	9:  combat.NewAscension(5, 1480, 188, 71, 372, 9, 9, 7, 7),
	10: combat.NewAscension(5, 1760, 240, 86, 378, 9, 9, 9, 11),
	11: combat.NewAscension(5, 2080, 288, 102, 397, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2420, 344, 119, 416, 11, 11, 11, 11),
}

// 第四段六轮的接触次数同时决定回能、削韧与四弦易伤。
var flurryHits = [...]int{2, 5, 5, 5, 5, 8}

func flurryResource(hits int) combat.Resource {
	n := float64(hits)
	return combat.Resource{EnergyGain: n * .2199, ToughnessRatio: n * .0541, Hits: hits}
}

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "左来右往", Description: "芃芃施放普攻第四段时，自身韧性效果提升1级。芃芃获得普攻第四段的被动增益效果时，该增益效果层数翻倍。芃芃的星鸣技伤害倍率提高8%。"},
		{Name: "刚中带柔", Description: "芃芃施放强化星鸣技后，全队火属性与地属性伤害提高8%，持续24秒。"},
		{Name: "虚中藏实", Description: "攻击力提高40点，能量回复增幅提高4%。", Attack: 40, Bonuses: []combat.Buff{{EnergyRecharge: .04}}},
		{Name: "进退有度", Description: "芃芃普攻第四段每击命中敌方时，敌方受到的地属性伤害与火属性伤害提高2%，持续24秒，可叠加8层。"},
		{Name: "动静结合", Description: "防御力提高50点，生命值提高600点。", Defense: 50, HP: 600},
		{Name: "亦阴宜阳", Description: "芃芃的星决技最后一击命中敌方后，额外获得1枚地印记，并使自身攻击力提高15%，持续24秒。"},
	},
	Ascensions: ascensions,
	ID:         "pengpeng", Name: "芃芃", Role: "增幅", Element: "fire", Elements: []string{"fire", "earth"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		// 10100701 首段自动衔接 10100702，分开结算 088 单击与 007/100 三击。
		"light1":      {EnergyGain: .73, ToughnessRatio: .1833},
		"light2":      {EnergyGain: 3 * .36, ToughnessRatio: 3 * .0888, Hits: 3},
		"light3":      {EnergyGain: 1.07, ToughnessRatio: .2666},
		"flurry1":     flurryResource(flurryHits[0]),
		"flurry2":     flurryResource(flurryHits[1]),
		"flurry3":     flurryResource(flurryHits[2]),
		"flurry4":     flurryResource(flurryHits[3]),
		"flurry5":     flurryResource(flurryHits[4]),
		"flurry6":     flurryResource(flurryHits[5]),
		"flurryHit":   flurryResource(1),
		"heavy":       {EnergyGain: 4 * .36, ToughnessRatio: 4 * .0895, Hits: 4},
		"heavyFollow": {EnergyGain: 5 * .5699, ToughnessRatio: 5 * .1433, Hits: 5},
		// 下列三招按单击录入，在授予地印的节点切换削韧效率。
		"eHit":    {EnergyGain: .7599, ToughnessRatio: .1888},
		"qHit":    {ToughnessRatio: .2981},
		"exitHit": {EnergyGain: .31, ToughnessRatio: .077, Untagged: true}, // 101007101 仅 22、31。
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
