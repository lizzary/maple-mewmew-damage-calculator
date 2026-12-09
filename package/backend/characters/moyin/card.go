package moyin

import (
	"fmt"
	"maple/combat"
)

type card struct {
	skillLevels map[string]int
	lightStage  int
	follow      combat.Action // E、入场技的追击分别随其来源升级
	recharge    [2]int        // 没有剩余充能时显示下一次可用时刻
}

func (c *card) ReduceRecharge(ms int) {
	for i := range c.recharge {
		c.recharge[i] = max(0, c.recharge[i]-ms)
	}
}

func (c *card) ratio(table string, skill combat.Action) float64 {
	return skills[table][max(1, c.skillLevels[string(skill)])-1] / 100
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "equip" && sig.Slot == ctx.Slot() {
		ctx.Buff(combat.Buff{Key: "moyin.glory", Name: "哈库茵之耀", Target: "self", FinalOverlimitDamage: 0.20})
	}
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		if c.follow != "" {
			origin := c.follow
			return combat.Plan{Name: "哈库茵剑舞·追击", ResourceKey: "follow", DurationMS: 500, Apply: func(ctx combat.Context) {
				c.follow = ""
				c.lightStage = 3
				ctx.Hit(combat.Hit{Name: "哈库茵剑舞·追击", Ratio: c.ratio(string(origin)+"Follow", origin)})
				ctx.Buff(combat.Buff{Key: "moyin.brilliance", Name: "璀璨", Target: "self", DurationMS: 8000})
				ctx.Burst("thunder", ctx.ConsumeMarks("thunder", 1))
			}}, nil
		}
		stage := c.lightStage%5 + 1
		name := fmt.Sprintf("哈库茵剑舞·轻击%d", stage)
		return combat.Plan{Name: name, ResourceKey: fmt.Sprintf("light%d", stage), DurationMS: 500, Apply: func(ctx combat.Context) {
			c.lightStage = stage
			// 公测原生五段雷伤共 363%、风伤共 203%；分别按各段占比分配该等级的总倍率。
			ctx.Hit(combat.Hit{Name: name + "·雷", Ratio: c.ratio("light", action) * lightThunder[stage-1] / 363})
			ctx.Hit(combat.Hit{Name: name + "·风", Element: "wind", Ratio: c.ratio("lightWind", action) * lightWind[stage-1] / 203})
			if stage == 4 && ctx.HasBuff("moyin.brilliance") {
				ctx.Burst("thunder", ctx.ConsumeMarks("thunder", 1))
			}
			if stage == 5 {
				ctx.AddMarks("thunder", 1)
			}
		}}, nil
	case combat.Heavy:
		return combat.Plan{Name: "哈库茵剑舞·重击", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage, c.follow = 0, ""
			ctx.Hit(combat.Hit{Name: "哈库茵剑舞·重击", Ratio: c.ratio("heavy", action)})
			if ctx.Marks("thunder") > 0 {
				ctx.RestoreEnergy(3)
			} // 已确认两次刀击与一次终结，共三个接触。
		}}, nil
	case combat.E:
		if ctx.Now() < c.recharge[0] {
			return combat.Plan{}, fmt.Errorf("涌雷动之跃充能还剩 %d ms", c.recharge[0]-ctx.Now())
		}
		return combat.Plan{Name: "涌雷动之跃", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage, c.follow = 0, combat.E
			ctx.Hit(combat.Hit{Name: "涌雷动之跃", Ratio: c.ratio("e", action)})
			// 充能逐次回复，Q 刷新全部充能。
			c.recharge = [2]int{c.recharge[1], max(c.recharge[1], ctx.Now()) + combat.SkillCooldown(ctx, 15000)}
			combat.SetRemainingSkillCooldown(ctx, max(0, c.recharge[0]-ctx.Now()))
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "绽华章之舞", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage, c.follow = 0, ""
			ctx.Hit(combat.Hit{Name: "绽华章之舞", Ratio: c.ratio("q", action)})
			for _, el := range []string{"thunder", "wind"} {
				ctx.BurstOnce(el, ctx.ConsumeMarks(el, 2))
			}
			c.recharge = [2]int{}
			ctx.SetCooldown("e", 0)
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "凝飓风之旋", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage, c.follow = 0, combat.Entry
			ctx.Hit(combat.Hit{Name: "凝飓风之旋", Ratio: c.ratio("entry", action)})
			ctx.SetCooldown("entry", 24000)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(combat.Context) { c.lightStage, c.follow = 0, "" }}, nil
	case combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("末音不支持动作 %q", action)
	}
}
