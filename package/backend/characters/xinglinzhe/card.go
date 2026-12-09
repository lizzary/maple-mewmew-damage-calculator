package xinglinzhe

import (
	"fmt"
	"maple/combat"
	"math/rand/v2"
)

type card struct {
	levels     map[string]int
	stage      int
	thrustFrom combat.Action
	random     *rand.Rand
}

func (c *card) ratio(key string, origin combat.Action) float64 {
	return skills[key][max(1, c.levels[string(origin)])-1] / 100
}

// 满层时在其余未满属性中等概率抽取，每次模拟使用同一初始种子以便复算。
func (c *card) copyMark(ctx combat.Context) {
	last := ctx.LastMark()
	if last == "" {
		return
	}
	if ctx.Marks(last) < 5 {
		ctx.AddMarks(last, 1)
		return
	}
	var available []string
	for _, el := range [...]string{"fire", "water", "ice", "wind", "wood", "earth", "thunder", "light", "dark"} {
		if ctx.Marks(el) < 5 {
			available = append(available, el)
		}
	}
	if len(available) > 0 {
		ctx.AddMarks(available[c.random.IntN(len(available))], 1)
	}
}

func radiance(ctx combat.Context) {
	ctx.Buff(combat.Buff{Key: "xinglinzhe.radiance", Name: "辉映", Target: "team", DefensePenetration: .10, DurationMS: effectDuration})
}

func (c *card) Plan(ctx combat.Context, a combat.Action) (combat.Plan, error) {
	switch a {
	case combat.Light:
		if c.thrustFrom != "" {
			source := c.thrustFrom
			return combat.Plan{Name: "跃动之星·突刺", ResourceKey: "thrust", DurationMS: 500, Apply: func(ctx combat.Context) {
				c.thrustFrom, c.stage = "", 2
				ctx.Hit(combat.Hit{Name: "跃动之星·突刺", Ratio: c.ratio("thrust", source)})
			}}, nil
		}
		stage := c.stage%lightStages + 1
		name := fmt.Sprintf("跃动之星·轻击%d", stage)
		return combat.Plan{Name: name, ResourceKey: fmt.Sprintf("light%d", stage), DurationMS: 500, Apply: func(ctx combat.Context) {
			c.stage = stage
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio("light", a) * lightParts[stage-1] / 202})
		}}, nil
	case combat.Heavy:
		key, name := "heavy", "跃动之星·重击"
		if c.stage >= 4 {
			key, name = "derivedHeavy", "跃动之星·派生重击"
		}
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage, c.thrustFrom = 0, ""
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, a)})
			if key == "derivedHeavy" {
				radiance(ctx)
				c.thrustFrom = a
			}
		}}, nil
	case combat.E:
		if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("明耀之光冷却还剩 %d ms", left)
		}
		return combat.Plan{Name: "明耀之光", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage, c.thrustFrom = 0, a
			ctx.Hit(combat.Hit{Name: "明耀之光", Ratio: c.ratio("e", a)})
			c.copyMark(ctx)
			radiance(ctx)
			ctx.Buff(combat.Buff{Key: "xinglinzhe.resonance", Name: "星之鸣响", Target: "enemy", Vulnerability: .10, DurationMS: effectDuration})
			ctx.SetCooldown("e", 24000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "终将归于星海", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage, c.thrustFrom = 0, ""
			ctx.Hit(combat.Hit{Name: "终将归于星海", Ratio: c.ratio("q", a)})
			c.copyMark(ctx)
		}}, nil
	case combat.Exit:
		p := combat.Plan{Apply: func(combat.Context) { c.stage, c.thrustFrom = 0, "" }}
		if ctx.Cooldown("exit") == 0 {
			p = combat.Plan{Name: "星辉之环", Apply: func(ctx combat.Context) {
				c.stage, c.thrustFrom = 0, ""
				c.copyMark(ctx)
				ctx.Buff(combat.Buff{Key: "xinglinzhe.ring", Name: "星辉之环", Target: "team", Attack: c.ratio("exit", a), DurationMS: effectDuration})
				ctx.SetCooldown("exit", 24000)
			}}
		}
		return p, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("星临者不支持动作 %q", a)
	}
}
