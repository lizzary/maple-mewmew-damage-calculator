package katalu

import (
	"fmt"
	"maple/combat"
)

type card struct {
	tuning     int
	levels     map[string]int
	stage      int
	nextTalent int
}

func (c *card) ratio(table string, action combat.Action) float64 {
	return skills[table][max(1, c.levels[string(action)])-1] / 100
}

// 两种护盾可以并存。只检查卡塔露自己的来源，耕种之时等其他护盾不触发技能条件。
func shielded(ctx combat.Context) bool {
	return ctx.HasBuff("katalu.counter") || ctx.HasBuff("katalu.will")
}

func (c *card) grantShield(ctx combat.Context, key, name string, ratio float64) {
	// 108005151/160/401/402 的函数 24 使用 DEF[4]，只有直伤的函数 23 使用 DEF[0]。
	shield := combat.Buff{Key: key, Name: name, Target: "active", Shield: ctx.BaseDefense() * ratio, DurationMS: 24000}
	if c.tuning >= 1 {
		shield.DurationMS = 0
	}
	ctx.Buff(shield)
	// 木桩不消耗护盾。两种永久盾共用一份主控增益，刷新护盾不重复叠加。
	if c.tuning >= 1 && !ctx.HasBuff("katalu.protection") {
		bonus := combat.Buff{Key: "katalu.protection", Name: "弯角初露·持盾", Target: "active", BreakEfficiency: .10}
		if c.tuning >= 2 {
			bonus.Damage = .10
		}
		if c.tuning >= 4 {
			bonus.Reduction = .20
		}
		ctx.Buff(bonus)
	}
	if ctx.Now() >= c.nextTalent {
		ctx.ReduceTeamSkillCooldown(1000)
		ctx.Log("立于伙伴之前")
		c.nextTalent = ctx.Now() + 10000
	}
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		stage := c.stage%3 + 1
		key := fmt.Sprintf("light%d", stage)
		name := fmt.Sprintf("坚盾乱打·轻击%d", stage)
		responseFrame := [...]int{9, 7, 7}[stage-1]
		return combat.Plan{Name: name, ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(lightFrames[stage-1]), KiboResponseFrame: responseFrame, Apply: func(ctx combat.Context) {
			c.stage = stage
			ctx.Hit(combat.Hit{Name: name + "·火", Element: "fire", Ratio: c.ratio(key, action)})
			ctx.ApplyResource(key)
			if stage == 3 {
				ctx.Hit(combat.Hit{Name: name + "·地", Element: "earth", Ratio: c.ratio("lightEarth", action)})
				ctx.ApplyResource("lightEarth")
			}
		}}, nil
	case combat.Heavy:
		return combat.Plan{Name: "坚盾乱打·反击", DurationMS: combat.FramesMS(heavyFrames), Apply: func(ctx combat.Context) {
			c.stage = 0
			// 17478230046490000 和 17458302424180000 均在第 0 帧获得护盾。
			c.grantShield(ctx, "katalu.counter", "坚盾乱打·护盾", c.ratio("counterShield", action))
			ctx.Hit(combat.Hit{Name: "坚盾乱打·反击", Element: "fire", Ratio: c.ratio("heavy", action)})
		}}, nil
	case combat.E:
		if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("掩身冲锋冷却还剩 %d ms", left)
		}
		return combat.Plan{Name: "掩身冲锋", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(eFrames), KiboResponseFrame: 17, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "掩身冲锋", Flat: ctx.Defense() * c.ratio("e", action)})
			ctx.ApplyResource("e")
			if shielded(ctx) {
				for _, elem := range []string{"fire", "earth"} {
					if ctx.ConsumeMarks(elem, 1) > 0 {
						ctx.Burst(elem, 1)
						vulnerability := c.ratio("vulnerability", action)
						if c.tuning >= 6 {
							vulnerability = .20
						}
						ctx.Buff(combat.Buff{Key: "katalu.exposed", Name: "掩身冲锋·易伤", Target: "enemy", Vulnerability: vulnerability, DurationMS: 24000})
						break
					}
				}
			}
			// 17458301732250000 第 86 帧先检查消印（175），随后四次 100，
			// 第 101 帧第十击后获得地印，最后三次 129 享受新增地印。
			ctx.ApplyResource("eMiddle")
			ctx.AddMarks("earth", 1)
			ctx.ApplyResource("eTail")
			ctx.SetCooldown("e", 24000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "弯角的意志", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			c.stage = 0
			c.grantShield(ctx, "katalu.will", "弯角的意志·护盾", c.ratio("willShield", action))
			ctx.Hit(combat.Hit{Name: "弯角的意志", Flat: ctx.Defense() * c.ratio("q", action)})
			ctx.ApplyResource("q")
			// 第 230 帧地印影响最后三击。
			ctx.AddMarks("earth", 1)
			ctx.ApplyResource("qTail")
		}}, nil
	case combat.Exit:
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.stage = 0 }}, nil
		}
		return combat.Plan{Name: "不屈者", Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "不屈者", Flat: ctx.Defense() * c.ratio("exit", action)})
			if shielded(ctx) {
				ratio := c.ratio("exitAttack", action)
				if c.tuning >= 6 {
					ratio = .40
				}
				ctx.Buff(combat.Buff{Key: "katalu.unyielding", Name: "不屈者·攻击", Target: "active", AttackFlat: ctx.BaseDefense() * ratio, DurationMS: 24000})
			}
			ctx.SetCooldown("exit", 24000)
		}}, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("卡塔露不支持动作 %q", action)
	}
}
