package midi

import (
	"fmt"

	"maple/characters/progression"
	"maple/combat"
)

type card struct {
	tuning           int
	levels           map[string]int
	stage, hunted    int
	chargedUntil     int
	energyGeneration int
}

func (c *card) ratio(key string, action combat.Action) float64 {
	return skills[key][max(1, c.levels[string(action)])-1] / 100
}

func (c *card) charge(ctx combat.Context) {
	c.chargedUntil = ctx.Now() + 24000
	ctx.Log("获得蓄电")
	if c.tuning >= 6 {
		ctx.Buff(combat.Buff{Key: "midi.charged", Name: "向着天边飞去", Target: "self", Element: "thunder", Damage: .20, DurationMS: 24000})
	}
}

func (c *card) heavy(ctx combat.Context) combat.Plan {
	// 输入没有蓄力档，重击按三段满蓄力。蓄电由施放时判定；消耗和印记在命中时结算。
	arrows := 1
	if ctx.Now() < c.chargedUntil {
		arrows = 3
	}
	frames := heavyFrames
	quick := c.tuning >= 4 && ctx.HasBuff("midi.quick")
	if quick {
		frames = quickHeavyFrames
	}
	return combat.Plan{Name: "破空箭·满蓄力", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(frames), Apply: func(ctx combat.Context) {
		c.stage, c.chargedUntil = 0, 0
		if quick {
			// 108003191 在放箭前生效；同一星决只加速一次。
			ctx.RemoveBuff("midi.quick")
			ctx.Buff(combat.Buff{Key: "midi.strength", Name: "飞越迷雾·超限强度", Target: "team", Overlimit: .15, DurationMS: 24000})
		}
		if !ctx.HasBuff("midi.hunted") {
			c.hunted = 0
		}
		// 两支追加箭按同档满蓄力倍率；同一时刻依次命中，各自施加追猎并留下一个球。
		for range arrows {
			ctx.Hit(combat.Hit{Name: "破空箭·满蓄力", Ratio: c.ratio("heavy", combat.Heavy)})
			ctx.ApplyResource("heavy")
			if arrows == 3 && c.tuning >= 1 {
				ctx.RestoreEnergy(2)
			}
			c.hunted = min(3, c.hunted+1)
			ctx.Buff(combat.Buff{Key: "midi.hunted", Name: "追猎", Target: "enemy", Element: "thunder", DurationMS: 24000, Vulnerability: float64(c.hunted) * c.ratio("hunted", combat.Heavy)})
		}
		if arrows == 3 {
			ctx.AddMarks("thunder", 1)
			if c.tuning >= 6 {
				ctx.RemoveBuff("midi.charged")
			}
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
		return combat.Plan{Name: name, ResourceKey: fmt.Sprintf("light%d", stage+1), DurationMS: combat.FramesMS(lightFrames[stage]), Apply: func(ctx combat.Context) {
			c.stage = stage + 1
			ctx.Hit(combat.Hit{Name: name, Ratio: progression.Ratio(lightPortions[stage], c.levels["light"])})
		}}, nil
	case combat.Heavy:
		return c.heavy(ctx), nil
	case combat.E:
		if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("迅风箭冷却还剩 %d ms", left)
		}
		return combat.Plan{Name: "迅风箭", DurationMS: combat.FramesMS(eFrames), KiboResponseFrame: 27, Apply: func(ctx combat.Context) {
			c.stage = 0
			ratio := c.ratio("e", action)
			if c.tuning >= 1 {
				ratio *= 1.08
			}
			ctx.Hit(combat.Hit{Name: "迅风箭", Ratio: ratio})
			ctx.AddMarks("thunder", 1)
			c.charge(ctx)
			ctx.Buff(combat.Buff{Key: "midi.wing", Name: "破穹之翼", Target: "active", DurationMS: 24000, Attack: .10})
			// 108003163 不在首帧触发，持续 10 秒。同一回能效果重新施放时刷新。
			c.energyGeneration++
			generation := c.energyGeneration
			for second := 1; second <= 10; second++ {
				ctx.After(second*1000, func(ctx combat.Context) {
					if generation == c.energyGeneration {
						ctx.RestoreTeamEnergy("", 1)
					}
				})
			}
			ctx.SetCooldown("e", 24000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "雷电强袭", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "雷电强袭·落雷", Ratio: c.ratio("q", action)})
			ctx.ApplyResource("q")
			// 单木桩只计首次箭矢命中，没有第二个目标可供弹射。
			ctx.Hit(combat.Hit{Name: "雷电强袭·闪电箭矢", Ratio: c.ratio("qArrow", action)})
			ctx.ApplyResource("qArrow")
			ctx.AddMarks("thunder", 3)
			ctx.Buff(combat.Buff{Key: "midi.thunder", Name: "雷电强袭·雷伤", Target: "active", Element: "thunder", DurationMS: 24000, Damage: c.ratio("qBonus", action)})
			c.charge(ctx)
			if c.tuning >= 4 {
				ctx.Buff(combat.Buff{Key: "midi.quick", Name: "飞越迷雾·快速蓄力", Target: "self"})
			}
		}}, nil
	case combat.Exit:
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.stage = 0 }}, nil
		}
		return combat.Plan{Name: "唤雷箭", Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "唤雷箭", Ratio: 11 * c.ratio("exit", action)})
			if c.tuning >= 2 {
				ctx.Buff(combat.Buff{Key: "midi.exit", Name: "心脏砰砰直跳", Target: "enemy", Element: "thunder", Vulnerability: .15, DurationMS: 24000})
			}
			ctx.AddMarks("thunder", 1)
			ctx.SetCooldown("exit", 24000)
		}}, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("米蒂不支持动作 %q", action)
	}
}
