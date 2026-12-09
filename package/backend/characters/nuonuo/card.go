package nuonuo

import (
	"fmt"
	"maple/combat"
)

type card struct {
	levels          map[string]int
	stage           int
	chargedFollowup bool
}

func (c *card) ratio(table string, action combat.Action) float64 {
	return skills[table][max(1, c.levels[string(action)])-1] / 100
}

func (c *card) heavy() combat.Plan {
	// 没有蓄力档输入，重击统一蓄满。技能派生走同一重击倍率、削韧分支和时长。
	return combat.Plan{Name: "咻咻嘿咻·三段蓄力", Action: combat.Heavy, ResourceKey: "heavy", DurationMS: 1000, Apply: func(ctx combat.Context) {
		c.stage, c.chargedFollowup = 0, false
		ctx.Hit(combat.Hit{Name: "咻咻嘿咻·三段蓄力", Ratio: c.ratio("heavy", combat.Heavy)})
		if n := ctx.ConsumeMarks("earth", 1); n > 0 {
			ctx.BurstOnce("earth", n)
			ctx.Pursuit(n)
			ctx.ApplyResource("heavyBreak")
		}
		ctx.Buff(combat.Buff{Key: "nuonuo.hammer", Name: "铛铛铛", Target: "team", Attack: .15, DurationMS: 24000})
	}}
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		if c.chargedFollowup {
			return c.heavy(), nil
		}
		stage := c.stage%5 + 1
		key := fmt.Sprintf("light%d", stage)
		name := fmt.Sprintf("咻咻嘿咻·轻击%d", stage)
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: 500, Apply: func(ctx combat.Context) {
			c.stage = stage
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, action)})
		}}, nil
	case combat.Heavy:
		return c.heavy(), nil
	case combat.E:
		if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("轰隆隆锤冷却还剩 %d ms", left)
		}
		return combat.Plan{Name: "轰隆隆锤", DurationMS: 1000, Apply: func(ctx combat.Context) {
			// 派生窗口无公开秒数，按紧接技能的下一次普攻处理。奇波瞬发保留派生。
			c.stage, c.chargedFollowup = 0, true
			ctx.Hit(combat.Hit{Name: "轰隆隆锤", Ratio: c.ratio("e", action)})
			ctx.AddMarks("earth", 1)
			ctx.SetCooldown("e", 16000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "呼拉拉猛锤", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage, c.chargedFollowup = 0, true
			ctx.Hit(combat.Hit{Name: "呼拉拉猛锤", Ratio: c.ratio("q", action)})
			n := ctx.ConsumeMarks("earth", 3)
			if n > 0 {
				ctx.BurstOnce("earth", n)
				ctx.Pursuit(n)
				ctx.ApplyResource("qBreak")
			}
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "嘭咚锤", DurationMS: 1000, Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: "嘭咚锤", Ratio: c.ratio("entry", action)})
			ctx.SetCooldown("entry", 24000)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(combat.Context) { c.stage, c.chargedFollowup = 0, false }}, nil
	case combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("诺诺不支持动作 %q", action)
	}
}
