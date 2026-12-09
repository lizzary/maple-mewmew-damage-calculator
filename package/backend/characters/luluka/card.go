package luluka

import (
	"fmt"
	"maple/combat"
	"math"
)

type card struct {
	levels map[string]int
	stage  int
	// 每次充能按顺序恢复。记录最近一次消耗的充能何时补满。
	fullyChargedAt    int
	courageGeneration int
}

func (c *card) ReduceRecharge(ms int) {
	c.fullyChargedAt = max(0, c.fullyChargedAt-ms)
}

func (c *card) ratio(table string, skill combat.Action) float64 {
	return skills[table][max(1, c.levels[string(skill)])-1] / 100
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		stage := c.stage%3 + 1
		name := fmt.Sprintf("涟漪之舞·轻击%d", stage)
		return combat.Plan{Name: name, DurationMS: 500, Apply: func(ctx combat.Context) {
			c.stage = stage
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio("light", action) / 3})
		}}, nil
	case combat.Heavy:
		// 输入没有蓄力档位，按蓄满三段合并命中；加速蓄力沿用项目统一的重击时长。
		return combat.Plan{Name: "涟漪之舞·三段蓄力", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "涟漪之舞·三段蓄力", Ratio: c.ratio("heavy", action)})
			ctx.AddMarks("water", 1)
			ctx.Buff(combat.Buff{Key: "luluka.flow", Name: "流水之灵", Target: "enemy", DurationMS: 24000, DefenseReduction: c.ratio("defense", action)})
		}}, nil
	case combat.E:
		if remaining := ctx.Cooldown("e"); remaining > 0 {
			return combat.Plan{}, fmt.Errorf("洑流之源下次充能还需 %d ms", remaining)
		}
		return combat.Plan{Name: "洑流之源", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "洑流之源", Ratio: c.ratio("e", action)})
			recharge := combat.SkillCooldown(ctx, 24000)
			c.fullyChargedAt = max(ctx.Now(), c.fullyChargedAt) + recharge
			combat.SetRemainingSkillCooldown(ctx, max(0, c.fullyChargedAt-recharge-ctx.Now()))
			bonus := min(.20, c.ratio("wisdomCrit", action)+.01*math.Floor(ctx.BaseHP()/1600))
			// 智慧之灵存在十秒，召唤时施加一次24秒暴击率；第二只刷新同名效果。
			ctx.Buff(combat.Buff{Key: "luluka.wisdomCrit", Name: "智慧之灵·暴击率", Target: "team", DurationMS: 24000, CritRate: bonus})
			ctx.Buff(combat.Buff{Key: fmt.Sprintf("luluka.wisdom.%d", ctx.Now()), Name: "智慧之灵", Target: "self", DurationMS: 10000})
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "万灵的誓约", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "万灵的誓约", Ratio: c.ratio("q", action)})
			for _, element := range []string{"water", "ice"} {
				if ctx.ConsumeMarks(element, 1) > 0 {
					ctx.Burst(element, 1)
					ctx.Buff(combat.Buff{Key: "luluka.courageCrit", Name: "万灵的誓约·暴击率", Target: "team", DurationMS: 24000, CritRate: c.ratio("courageCrit", action)})
					break
				}
			}
			c.summonCourage(ctx)
		}}, nil
	case combat.Exit:
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.stage = 0 }}, nil
		}
		return combat.Plan{Name: "幽浪之声", Healing: true, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.SetCooldown("exit", 24000)
			ctx.Buff(combat.Buff{Key: "luluka.vitality", Name: "活力之灵", Target: "team", DurationMS: 12000})
			for tick := 1; tick <= 6; tick++ {
				ctx.After(tick*2000, func(ctx combat.Context) {
					ctx.Log("活力之灵·全队治疗")
					ctx.Heal(combat.Heal{Name: "活力之灵", Action: action, Amount: ctx.MaxHP() * c.ratio("exit", action)})
					bonus := min(.30, .15+.01*math.Floor(ctx.BaseHP()/1000))
					ctx.Buff(combat.Buff{Key: "luluka.shaman", Name: "萨满的祈愿", Target: "team", CritDamage: bonus, DurationMS: 24000})
				})
			}
		}}, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("璐璐卡不支持动作 %q", action)
	}
}

func (c *card) summonCourage(ctx combat.Context) {
	c.courageGeneration++
	generation := c.courageGeneration
	ctx.Hit(combat.Hit{Name: "勇气之灵·降临", Element: "ice", Ratio: c.ratio("arrival", combat.Q)})
	ctx.AddMarks("ice", 1)
	ctx.Buff(combat.Buff{Key: "luluka.courage", Name: "勇气之灵", Target: "self", DurationMS: 40000})
	// 资料只有三种攻击倍率，暂按每两秒轮换一招，40秒结束前的最后一次在第38秒。
	attacks := [...]struct{ key, name string }{{"bite", "啃咬"}, {"tear", "撕裂"}, {"icicle", "冰锥"}}
	for tick := 1; tick*2000 < 40000; tick++ {
		attack := attacks[(tick-1)%len(attacks)]
		ctx.After(tick*2000, func(ctx combat.Context) {
			if generation == c.courageGeneration {
				ctx.Hit(combat.Hit{Name: "勇气之灵·" + attack.name, Element: "ice", Ratio: c.ratio(attack.key, combat.Q)})
			}
		})
	}
}
