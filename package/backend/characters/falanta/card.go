package falanta

import (
	"fmt"
	"maple/combat"
)

type card struct {
	skillLevels map[string]int
	lightStage  int
	chaseStage  int
	chaseUntil  int
	wingStacks  int
}

func (c *card) ratio(table string, skill combat.Action) float64 {
	return skills[table][max(1, c.skillLevels[string(skill)])-1] / 100
}

// 自动选风印记优先；需要两枚时必须同属性且足量。
func markType(ctx combat.Context, count int) string {
	for _, el := range []string{"wind", "thunder"} {
		if ctx.Marks(el) >= count {
			return el
		}
	}
	return ""
}

func (c *card) spend(ctx combat.Context, el string, count int) {
	if el == "" {
		return
	}
	spent := ctx.ConsumeMarks(el, count)
	ctx.BurstOnce(el, spent)
	ctx.Pursuit(spent)
}

func (c *card) wings(ctx combat.Context) {
	if !ctx.HasBuff("falanta.wings") {
		c.wingStacks = 0
	}
	c.wingStacks = min(6, c.wingStacks+1)
	ctx.Buff(combat.Buff{Key: "falanta.wings", Name: "扬翼", Target: "active", CritDamage: 0.08 * float64(c.wingStacks), DurationMS: 24000})
}

func (c *card) openChase(ctx combat.Context) {
	c.chaseStage = 1
	c.chaseUntil = ctx.Now() + 2000
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		// 本项目没有按键帧输入，连续轻击视作满足追击时机，E 窗口采用文案的 2 秒。
		if c.chaseStage != 0 && ctx.Now() < c.chaseUntil {
			stage := c.chaseStage
			key := fmt.Sprintf("chase%d", stage)
			resource := key
			if stage >= 2 && markType(ctx, 1) != "" {
				resource += "Break"
			}
			name := fmt.Sprintf("疾风投羽·追击%d", stage)
			return combat.Plan{Name: name, ResourceKey: resource, DurationMS: 500, Apply: func(ctx combat.Context) {
				c.wings(ctx)
				ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, action)})
				if stage >= 2 {
					c.spend(ctx, markType(ctx, 1), 1)
				}
				if stage == 3 {
					c.chaseStage = 0
				} else {
					c.chaseStage = stage + 1
				}
			}}, nil
		}
		stage := c.lightStage%4 + 1
		key := fmt.Sprintf("light%d", stage)
		name := fmt.Sprintf("疾风投羽·轻击%d", stage)
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: 500, Apply: func(ctx combat.Context) {
			c.lightStage = stage
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio("light", action) * lightStageRatio[stage-1] / 263})
			c.openChase(ctx)
		}}, nil
	case combat.Heavy:
		return combat.Plan{Name: "疾风投羽·重击", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage, c.chaseStage = 0, 0
			ctx.Hit(combat.Hit{Name: "疾风投羽·重击", Ratio: c.ratio("heavy", action)})
		}}, nil
	case combat.E:
		if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("斩彻裂空冷却还剩 %d ms", left)
		}
		return combat.Plan{Name: "斩彻裂空", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "斩彻裂空", Ratio: c.ratio("e", action)})
			ctx.AddMarks("wind", 2)
			c.openChase(ctx)
			ctx.Buff(combat.Buff{Key: "falanta.brand", Name: "烙印", Target: "enemy", BrokenVulnerability: 0.15, DurationMS: 15000})
			ctx.SetCooldown("e", 18000)
		}}, nil
	case combat.Q:
		el := markType(ctx, 2)
		key := "q"
		if el != "" {
			key = "qBreak"
		}
		return combat.Plan{Name: "风暴再临", ResourceKey: key, DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage, c.chaseStage = 0, 0
			ctx.Hit(combat.Hit{Name: "风暴再临", Ratio: c.ratio("q", action)})
			c.spend(ctx, markType(ctx, 2), 2)
			if el != "" {
				ctx.Buff(combat.Buff{Key: "falanta.break", Name: "风暴再临·架势破坏效率", Target: "self", DurationMS: 15000, BreakEfficiency: 0.20})
			}
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "追猎之翼", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			c.wings(ctx)
			ctx.Hit(combat.Hit{Name: "追猎之翼", Ratio: c.ratio("entry", action)})
			c.openChase(ctx)
			ctx.SetCooldown("entry", 24000)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(combat.Context) { c.lightStage, c.chaseStage = 0, 0 }}, nil
	case combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("法兰塔不支持动作 %q", action)
	}
}
