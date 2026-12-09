package midi

import (
	"fmt"

	"maple/combat"
)

type card struct {
	levels        map[string]int
	stage, hunted int
	chargedUntil  int
}

func (c *card) ratio(key string, action combat.Action) float64 {
	return skills[key][max(1, c.levels[string(action)])-1] / 100
}

func (c *card) charge(ctx combat.Context) {
	c.chargedUntil = ctx.Now() + 24000
	ctx.Log("获得蓄电")
}

func (c *card) heavy(ctx combat.Context) combat.Plan {
	// 输入没有蓄力档，重击按三段满蓄力。蓄电由施放时判定；消耗和印记在命中时结算。
	arrows, key := 1, "heavy"
	if ctx.Now() < c.chargedUntil {
		arrows, key = 3, "chargedHeavy"
	}
	return combat.Plan{Name: "破空箭·满蓄力", ResourceKey: key, DurationMS: 1000, Apply: func(ctx combat.Context) {
		c.stage, c.chargedUntil = 0, 0
		if !ctx.HasBuff("midi.hunted") {
			c.hunted = 0
		}
		// 两支追加箭按同档满蓄力倍率；同一时刻依次命中，各自施加追猎并留下一个球。
		for range arrows {
			ctx.Hit(combat.Hit{Name: "破空箭·满蓄力", Ratio: c.ratio("heavy", combat.Heavy)})
			c.hunted = min(3, c.hunted+1)
			ctx.Buff(combat.Buff{Key: "midi.hunted", Name: "追猎", Target: "enemy", Element: "thunder", DurationMS: 24000, Vulnerability: float64(c.hunted) * c.ratio("hunted", combat.Heavy)})
		}
		if arrows == 3 {
			ctx.AddMarks("thunder", 1)
		}
		for tick := 1; tick <= 12; tick++ {
			// 每个已生成的球在两秒内均匀放电十二次，离场后仍由米蒂结算。
			ctx.After((tick*2000+11)/12, func(ctx combat.Context) {
				for range arrows {
					ctx.Hit(combat.Hit{Name: "闪电球·放电", Ratio: c.ratio("orb", combat.Heavy)})
					ctx.ApplyResource("orb")
				}
			})
		}
	}}
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		stage := c.stage % 3
		name := fmt.Sprintf("破空箭·轻击%d", stage+1)
		return combat.Plan{Name: name, ResourceKey: fmt.Sprintf("light%d", stage+1), DurationMS: 500, Apply: func(ctx combat.Context) {
			c.stage = stage + 1
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio("light", action) * lightPortions[stage] / 170})
		}}, nil
	case combat.Heavy:
		return c.heavy(ctx), nil
	case combat.E:
		if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("迅风箭冷却还剩 %d ms", left)
		}
		return combat.Plan{Name: "迅风箭", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "迅风箭", Ratio: c.ratio("e", action)})
			ctx.AddMarks("thunder", 1)
			c.charge(ctx)
			ctx.Buff(combat.Buff{Key: "midi.wing", Name: "破穹之翼", Target: "active", DurationMS: 24000, Attack: .10})
			for second := 1; second <= 10; second++ {
				ctx.After(second*1000, func(ctx combat.Context) { ctx.RestoreTeamEnergy("", 1) })
			}
			ctx.SetCooldown("e", 24000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "雷电强袭", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "雷电强袭·落雷", Ratio: c.ratio("q", action)})
			// 单木桩只计首次箭矢命中，没有第二个目标可供弹射。
			ctx.Hit(combat.Hit{Name: "雷电强袭·闪电箭矢", Ratio: c.ratio("qArrow", action)})
			ctx.AddMarks("thunder", 3)
			ctx.Buff(combat.Buff{Key: "midi.thunder", Name: "雷电强袭·雷伤", Target: "active", Element: "thunder", DurationMS: 24000, Damage: c.ratio("qBonus", action)})
			c.charge(ctx)
		}}, nil
	case combat.Exit:
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.stage = 0 }}, nil
		}
		return combat.Plan{Name: "唤雷箭", Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "唤雷箭", Ratio: 11 * c.ratio("exit", action)})
			ctx.AddMarks("thunder", 1)
			ctx.SetCooldown("exit", 24000)
		}}, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("米蒂不支持动作 %q", action)
	}
}
