package ainisi

import (
	"fmt"
	"maple/combat"
)

type card struct {
	tuning              int
	levels              map[string]int
	stage               int
	fromSkill           bool
	treatmentGeneration int
}

func (c *card) ratio(table string, action combat.Action) float64 {
	return skills[table][max(1, c.levels[string(action)])-1] / 100
}

func (c *card) heal(ctx combat.Context, name string, action combat.Action, ratio float64) {
	// 木桩不会使队员受伤。记录单人名义治疗量；低血量天赋没有触发条件。
	ctx.Log(fmt.Sprintf("%s·全队治疗 %.2f", name, ctx.MaxHP()*ratio))
	ctx.Heal(combat.Heal{Name: name, Action: action, Amount: ctx.MaxHP() * ratio})
	if c.tuning >= 4 {
		ctx.Buff(combat.Buff{Key: "ainisi.treatment", Name: "大草原上的红宝虫", Target: "team", HeavyDamage: .10, DurationMS: 24000})
	}
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		stage := c.stage%3 + 1
		key := fmt.Sprintf("light%d", stage)
		name := fmt.Sprintf("慈爱的惩戒·轻击%d", stage)
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: combat.FramesMS(lightFrames[stage-1]), Healing: stage == 3, Apply: func(ctx combat.Context) {
			c.stage, c.fromSkill = stage, false
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, action)})
			if stage == 3 {
				c.heal(ctx, name, action, c.ratio("lightHeal", action))
			}
		}}, nil
	case combat.Heavy:
		frames := heavyFrames
		key, name := "heavy", "慈爱的惩戒·重击"
		fromSkill := c.fromSkill
		if c.stage == 3 || fromSkill {
			frames = heavy2Frames
			key, name = "heavy2", "慈爱的惩戒·重击第二型"
		}
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: combat.FramesMS(frames), Healing: key == "heavy2", Apply: func(ctx combat.Context) {
			c.stage, c.fromSkill = 0, false
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, action)})
			if fromSkill {
				ctx.Buff(combat.Buff{Key: "ainisi.detective", Name: "西格尼侦探", Target: "enemy", Element: "light", Vulnerability: .08, DurationMS: 24000})
			}
			if key == "heavy2" {
				c.heal(ctx, name, action, c.ratio("heavyHeal", action))
			}
		}}, nil
	case combat.E:
		if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("不许捣乱哦冷却还剩 %d ms", left)
		}
		return combat.Plan{Name: "不许捣乱哦", DurationMS: combat.FramesMS(eFrames), Healing: true, KiboResponseFrame: 35, Apply: func(ctx combat.Context) {
			c.stage, c.fromSkill = 0, c.tuning >= 2
			ctx.Hit(combat.Hit{Name: "不许捣乱哦", Ratio: c.ratio("e", action)})
			c.heal(ctx, "不许捣乱哦", action, c.ratio("eHeal", action))
			ctx.AddMarks("light", 1)
			attack := c.ratio("eAttack", action)
			if c.tuning >= 1 {
				attack = .16
			}
			ctx.Buff(combat.Buff{Key: "ainisi.attack", Name: "不许捣乱哦·攻击", Target: "team", Attack: attack, DurationMS: 24000})
			ctx.SetCooldown("e", 24000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "治疗时间到", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Healing: true, Apply: func(ctx combat.Context) {
			c.stage, c.fromSkill = 0, false
			ctx.Hit(combat.Hit{Name: "治疗时间到", Ratio: c.ratio("q", action)})
			ctx.ApplyResource("q")
			for _, elem := range []string{"light", "earth"} {
				if ctx.ConsumeMarks(elem, 1) > 0 {
					ctx.Burst(elem, 1)
					bonus := c.ratio("heavyBonus", action)
					if c.tuning >= 6 {
						bonus = .30
						ctx.RestoreTeamEnergy("", 8)
					}
					ctx.Buff(combat.Buff{Key: "ainisi.heavy", Name: "治疗时间到·重击增伤", Target: "team", HeavyDamage: bonus, DurationMS: 24000})
					break
				}
			}
			// 112002107 和 112002125 同帧注入，首帧起每 2 秒各触发一次，
			// 持续 18100 ms。其他技能的治疗不触发这条回能。
			c.treatmentGeneration++
			generation := c.treatmentGeneration
			for tick := 0; tick < 10; tick++ {
				ctx.After(tick*2000, func(ctx combat.Context) {
					if c.treatmentGeneration == generation {
						c.heal(ctx, "治疗时间到", action, c.ratio("qHeal", action))
						ctx.RestoreTeamEnergy("", 1)
					}
				})
			}
		}}, nil
	case combat.Exit:
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.stage, c.fromSkill = 0, false }}, nil
		}
		return combat.Plan{Name: "后勤保障", Apply: func(ctx combat.Context) {
			c.stage, c.fromSkill = 0, false
			ctx.Buff(combat.Buff{Key: "ainisi.support", Name: "后勤保障", Target: "active", Attack: c.ratio("exit", action), DurationMS: 24000})
			ctx.SetCooldown("exit", 24000)
		}}, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("艾妮丝不支持动作 %q", action)
	}
}
