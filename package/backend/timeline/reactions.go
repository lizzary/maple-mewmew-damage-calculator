package timeline

import (
	"fmt"
	"maple/combat"
)

// The party shares both its marks and the five-second interval on 平和.
type reactionState struct {
	lastMark      string
	nextLightProc int // effect time
	dotUntil      int // last expiry of independent fire ticks, in effect time
	pursuitStacks int
}

func (a *actor) Marks(element string) int { return a.marks[element] }
func (a *actor) LastMark() string         { return a.lastMark }

func (a *actor) AddMarks(element string, count int) {
	if count <= 0 {
		return
	}
	before := a.Marks(element)
	a.marks[element] = before + min(count, 5-before)
	if a.marks[element] != before {
		a.lastMark = element
		a.markEvent(element, before)
	}
}

func (a *actor) ConsumeMarks(element string, count int) int {
	before := a.Marks(element)
	spent := min(before, max(0, count))
	if spent > 0 {
		a.marks[element] -= spent
		a.markEvent(element, before)
	}
	return spent
}

// markEvent logs a change from before to the current count. The name keeps its
// readable form; Element, Count and Delta carry the same change for clients.
func (a *actor) markEvent(element string, before int) {
	after := a.Marks(element)
	kind, count := "markGain", after-before
	if count < 0 {
		kind, count = "markConsume", -count
	}
	// The mark pool is shared, but wearer-only effects need the actual source.
	kibo := a.resolvingAction == combat.Kibo
	a.result.Events = append(a.result.Events, Event{TimeMS: a.now, Kind: "mark", Slot: a.slot,
		Name: fmt.Sprintf("%s 印记 %d → %d", element, before, after), Element: element, Count: after, Delta: after - before, Kibo: kibo})
	a.broadcast(combat.Signal{Kind: kind, Slot: a.slot, Action: a.resolvingAction, Element: element, Count: count, Kibo: kibo})
}

func (a *actor) Burst(element string, count int) {
	for range count {
		a.BurstOnce(element, 1)
	}
}

var burstNames = map[string]string{
	"fire": "火超限·烈焰", "water": "水超限·淹没", "ice": "冰超限·易碎",
	"wind": "风超限·风涡", "wood": "木超限·盛放", "earth": "地超限·超重",
	"thunder": "雷超限·雷暴", "light": "光超限·暴晒", "dark": "暗超限·崩解",
}

func (a *actor) BurstOnce(element string, marks int) {
	a.burstOnce(element, marks, false)
}

func (a *actor) KiboBurstOnce(element string, marks int) {
	a.burstOnce(element, marks, true)
}

// Each consumed mark contributes 40% of the instigator's ATK.
func (a *actor) burstOnce(element string, marks int, kibo bool) {
	name, ok := burstNames[element]
	if marks <= 0 || !ok {
		return
	}
	n := float64(marks)
	hit := combat.Hit{Name: name, Element: element, Kibo: kibo, Ratio: 0.4 * n, Overlimit: true}
	if element == "light" {
		// 997 has one 937/10000 break contact per explosion, independent of
		// mark count. Neither the true damage (996) nor 平和 (951) has one.
		if kibo {
			hit.ToughnessRatio = .0937
			a.RestoreKiboEnergy(.3799, 0)
		} else {
			hit.Toughness = .0937 * a.scaledBreakPower()
			a.recoverOnHit(.3799) // 997: one recoverSP per explosion, not per mark
		}
	}
	a.Hit(hit)
	b := combat.Buff{Key: "burst." + element, Name: name, DurationMS: 15000}
	switch element {
	case "wind":
		// Fixed recovery is independent of recharge.
		if kibo {
			a.kiboEnergy = min(a.kiboMaxEnergy, a.kiboEnergy+0.3*n)
		} else {
			a.RestoreFixedEnergy(0.3 * n)
		}
	case "light":
		// 996 has tags 22/307/313, so it does not benefit from tag 38.
		a.Hit(combat.Hit{Name: "暴晒·真实伤害", Element: element, NoElementTag: true, Kibo: kibo, Ratio: 0.3 * n, True: true})
	case "fire":
		const ticks = 6
		a.dotUntil = max(a.dotUntil, a.Now()+ticks*1000)
		for second := 1; second <= ticks; second++ {
			a.After(second*1000, func(ctx combat.Context) {
				ctx.Hit(combat.Hit{Name: "烈焰·持续伤害", Element: element, Kibo: kibo, Ratio: 0.1 * n, Overlimit: true, SecondaryOverlimit: true, Periodic: true})
			})
		}
	case "ice":
		b.Target, b.DurationMS = "enemy", 2500+500*marks
		a.Buff(b)
	case "water":
		b.Target, b.DefenseReduction = "enemy", 0.005*n
		a.Buff(b)
	case "wood":
		b.Target, b.Overlimit = "team", 0.006*n // 595: 60 per 10,000 per mark
		a.Buff(b)
	case "thunder":
		if kibo {
			b.Key += ".kibo"
			b.KiboOnly = true
		}
		b.Target, b.DefensePenetration = "self", 0.003*n
		a.Buff(b)
	case "earth":
		b.Target, b.BreakTaken = "enemy", 0.002*n // 695: 20 per 10,000 per mark
		a.Buff(b)
	case "dark":
		b.Target, b.ElementalDamage = "enemy", 0.004*n
		a.Buff(b)
	}
}

func (a *actor) Pursuit(stacks int) {
	next := min(6, a.pursuitStacks+max(0, stacks))
	if next != a.pursuitStacks {
		a.pursuitStacks = next
		a.Log(fmt.Sprintf("趁胜追击·%d层", next))
	}
}

// 公测教学 6701 以命中触发，首次持有后允许下一击触发，后续两次触发相隔至少五秒。
// 951 原始伤害组按每层 1% 攻击力取值，消耗前的命中也能触发平和。
func (a *actor) onMarkHit(kibo bool) {
	if n := a.Marks("light"); n > 0 && a.Now() >= a.nextLightProc {
		a.nextLightProc = a.Now() + 5000
		a.Hit(combat.Hit{Name: "光印记·平和", Kibo: kibo, Element: "light", Ratio: 0.01 * float64(n), Overlimit: true, SecondaryOverlimit: true})
	}
}
