package luluka

import (
	"fmt"
	"maple/characters/progression"
	"maple/combat"
)

type card struct {
	tuning    int
	levels    map[string]int
	stage     int
	fastHeavy bool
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
		stage := c.stage%len(lightFrames) + 1
		name := fmt.Sprintf("涟漪之舞·轻击%d", stage)
		responseFrame := [...]int{0, combat.Missing, 0}[stage-1]
		return combat.Plan{Name: name, ResourceKey: fmt.Sprintf("light%d", stage), DurationMS: combat.FramesMS(lightFrames[stage-1]), KiboResponseFrame: responseFrame, Apply: func(ctx combat.Context) {
			c.stage = stage
			c.fastHeavy = stage == len(lightFrames)
			ctx.Hit(combat.Hit{Name: name, Ratio: progression.Ratio(lightStageRatio[stage-1], c.levels[string(action)])})
		}}, nil
	case combat.Heavy:
		// 108002284 的四秒窗口按起手判断，直接打出第三段仍有重击动作时间。
		quick := ctx.HasBuff("luluka.quick")
		p := combat.Plan{Name: "涟漪之舞·三段蓄力", DurationMS: combat.FramesMS(heavyFrames), ResourceKey: combat.ManualResource}
		if quick {
			p.Name, p.DurationMS = "涟漪之舞·直接三蓄", combat.FramesMS(directHeavyFrames)
		} else if c.fastHeavy {
			// 普攻末段或 E 后紧接重击，瞬发奇波不打断派生。
			p.DurationMS = combat.FramesMS(fastHeavyFrames)
		}
		p.During = &combat.Buff{Key: "luluka.charge", Name: "水柱·蓄力", Target: "self", Poise: 1}
		if c.tuning >= 2 {
			p.During = &combat.Buff{Key: "luluka.guard", Name: "借我片刻的力量", Target: "self", Poise: 1, Reduction: .70}
		}
		p.Apply = func(ctx combat.Context) {
			c.stage, c.fastHeavy = 0, false
			if quick {
				ctx.RemoveBuff("luluka.quick")
			}
			// 第五击后授水印和减防。108002135×4 + 253 为 180%，249×4 为 60%。
			ratio := c.ratio("heavy", action)
			ctx.Hit(combat.Hit{Name: p.Name, Ratio: ratio * 3 / 4})
			ctx.ApplyResource("heavyStart")
			ctx.AddMarks("water", 1)
			ctx.Buff(combat.Buff{Key: "luluka.flow", Name: "流水之灵", Target: "enemy", DurationMS: 24000, DefenseReduction: c.ratio("defense", action)})
			ctx.Hit(combat.Hit{Name: p.Name + "·后四击", Ratio: ratio / 4})
			ctx.ApplyResource("heavyTail")
		}
		return p, nil
	case combat.E:
		if remaining := ctx.Cooldown("e"); remaining > 0 {
			return combat.Plan{}, fmt.Errorf("洑流之源下次充能还需 %d ms", remaining)
		}
		return combat.Plan{Name: "洑流之源", DurationMS: combat.FramesMS(eFrames), KiboResponseFrame: 27, Apply: func(ctx combat.Context) {
			c.stage, c.fastHeavy = 0, true
			ctx.Hit(combat.Hit{Name: "洑流之源", Ratio: c.ratio("e", action)})
			recharge := combat.SkillCooldown(ctx, 24000)
			c.fullyChargedAt = max(ctx.Now(), c.fullyChargedAt) + recharge
			combat.SetRemainingSkillCooldown(ctx, max(0, c.fullyChargedAt-recharge-ctx.Now()))
			bonus := min(.20, c.ratio("wisdomCrit", action)+.01*ctx.BaseHP()/1600)
			// 两只智慧之灵分别计时，全队的同名增益只刷新。
			ctx.Buff(combat.Buff{Key: "luluka.wisdomCrit", Name: "智慧之灵·暴击率", Target: "team", DurationMS: 24000, CritRate: bonus})
			duration := 10000
			if c.tuning >= 1 {
				duration = 20000
				ctx.Buff(combat.Buff{Key: "luluka.wisdomDamage", Name: "祖灵啊，请回应我", Target: "team", CritDamage: .20, DurationMS: 24000})
			}
			ctx.Buff(combat.Buff{Key: fmt.Sprintf("luluka.wisdom.%d", ctx.Now()), Name: "智慧之灵", Target: "self", DurationMS: duration})
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "万灵的誓约", DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			c.stage, c.fastHeavy = 0, false
			ctx.Hit(combat.Hit{Name: "万灵的誓约", Ratio: c.ratio("q", action)})
			for _, element := range []string{"water", "ice"} {
				if ctx.ConsumeMarks(element, 1) > 0 {
					ctx.Burst(element, 1)
					ctx.Buff(combat.Buff{Key: "luluka.courageCrit", Name: "万灵的誓约·暴击率", Target: "team", DurationMS: 24000, CritRate: c.ratio("courageCrit", action)})
					break
				}
			}
			c.summonCourage(ctx)
			if c.tuning >= 4 {
				ctx.Buff(combat.Buff{Key: "luluka.quick", Name: "灵魂彼此相连", Target: "self", DurationMS: 4000})
			}
		}}, nil
	case combat.Exit:
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.stage, c.fastHeavy = 0, false }}, nil
		}
		return combat.Plan{Name: "幽浪之声", Healing: true, Apply: func(ctx combat.Context) {
			c.stage, c.fastHeavy = 0, false
			ctx.SetCooldown("exit", 24000)
			ctx.Buff(combat.Buff{Key: "luluka.vitality", Name: "活力之灵", Target: "team", DurationMS: 12000})
			// 活力之灵 48006601 按 60 帧/秒折算六次治疗，回能对象取治疗时的主控。
			for _, frame := range [...]int{13, 125, 245, 370, 485, 605} {
				ctx.After(combat.FramesMS(frame), func(ctx combat.Context) {
					ctx.Log("活力之灵·全队治疗")
					ctx.Heal(combat.Heal{Name: "活力之灵", Action: action, Amount: ctx.MaxHP() * c.ratio("exit", action)})
					if c.tuning >= 2 {
						ctx.RestoreActiveEnergy(5)
					}
					if c.tuning >= 4 {
						ctx.RestoreEnergy(1)
					}
					bonus := min(.30, .15+.01*ctx.BaseHP()/1000)
					if c.tuning >= 6 {
						bonus += .30 // 480066002：基础45%，最高60%。
					}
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

func (c *card) courageHit(ctx combat.Context, name, table string) {
	ctx.Hit(combat.Hit{Name: "勇气之灵·" + name, Element: "ice", Ratio: c.ratio(table, combat.Q)})
	if c.tuning >= 6 {
		ctx.Buff(combat.Buff{Key: "luluka.shred", Name: "直到一切安宁", Target: "enemy", DefenseReduction: .20, DurationMS: 6000})
	}
}

func (c *card) summonCourage(ctx combat.Context) {
	c.courageGeneration++
	generation := c.courageGeneration
	c.courageHit(ctx, "降临", "arrival")
	ctx.AddMarks("ice", 1)
	spirit := combat.Buff{Key: "luluka.courage", Name: "勇气之灵", Target: "self", DurationMS: 40000}
	if c.tuning >= 6 {
		spirit.SummonMaxHP = 2 * ctx.MaxHP() * 2
	}
	ctx.Buff(spirit)
	// 31096301–03 各自冷却 4 秒，未确定 AI 出招间隔，暂按每两秒轮换一招。
	attacks := [...]struct{ key, name string }{{"bite", "啃咬"}, {"tear", "撕裂"}, {"icicle", "冰锥"}}
	for tick := 1; tick*2000 < 40000; tick++ {
		attack := attacks[(tick-1)%len(attacks)]
		ctx.After(tick*2000, func(ctx combat.Context) {
			if generation == c.courageGeneration {
				c.courageHit(ctx, attack.name, attack.key)
			}
		})
	}
}
