package timeline

import (
	"container/heap"

	"maple/combat"
)

const (
	expiry = iota
	tick
	ordinaryDecision
)

// Each heap holds deadlines in its own clock. A new stop changes the mapping
// of pending work without changing deadlines or rebuilding any heap.
type timer struct {
	stops TimeStops
	queue eventQueue
}

type scheduler struct {
	now    int // global simulation cursor
	timers [combat.ClockCount]timer
	serial int
}

func (s *scheduler) TimeMS(clock combat.Clock) int {
	return s.timers[clock].stops.At(s.now)
}

func (a *actor) Now() int { return a.TimeMS(combat.EffectClock) }

func (s *scheduler) beginCast(duration int, stop combat.TimeStop) error {
	windows, err := stop.Windows(duration)
	if err != nil {
		return err
	}
	for _, w := range windows {
		for _, clock := range [...]combat.Clock{combat.DungeonClock, combat.EffectClock} {
			s.timers[clock].stops.add(s.now+w[0], s.now+w[1])
		}
	}
	return nil
}

type scheduled struct {
	at, priority, seq int
	run               func()
}

func (a scheduled) before(b scheduled) bool {
	if a.at != b.at {
		return a.at < b.at
	}
	if a.priority != b.priority {
		return a.priority < b.priority
	}
	return a.seq < b.seq
}

type eventQueue []scheduled

func (q eventQueue) Len() int           { return len(q) }
func (q eventQueue) Less(i, j int) bool { return q[i].before(q[j]) }
func (q eventQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *eventQueue) Push(v any)        { *q = append(*q, v.(scheduled)) }
func (q *eventQueue) Pop() any {
	n := len(*q) - 1
	v := (*q)[n]
	(*q)[n] = scheduled{}
	*q = (*q)[:n]
	return v
}

func (s *scheduler) schedule(clock combat.Clock, ms, priority int, callback func()) {
	s.serial++
	at := s.TimeMS(clock) + max(0, ms)
	heap.Push(&s.timers[clock].queue, scheduled{at, priority, s.serial, callback})
}

func (a *actor) After(ms int, callback func(combat.Context)) {
	a.AfterOn(combat.EffectClock, ms, callback)
}

func (a *actor) AfterOn(clock combat.Clock, ms int, callback func(combat.Context)) {
	if ms <= 0 {
		callback(a)
		return
	}
	a.schedule(clock, ms, tick, func() { callback(a) })
}

func (a *actor) AtExpiry(ms int, callback func(combat.Context)) {
	a.schedule(combat.EffectClock, ms, expiry, func() { callback(a) })
}

// Compare only heap heads on the global axis. Expiry, registration order
// and finally action impact break ties across all clocks.
func (s *scheduler) next(to int) (scheduled, bool) {
	var next scheduled
	var queue *eventQueue
	for i := range s.timers {
		t := &s.timers[i]
		if len(t.queue) == 0 || t.queue[0].at > t.stops.At(to) {
			continue
		}
		ev := t.queue[0]
		ev.at = max(s.now, t.stops.deadline(ev.at))
		// 输入窗口同毫秒先结算收招、回能和手动指令。自主出招留到
		// 下一次推进，避免抢先开启与特技共享的冷却组。
		if ev.priority == ordinaryDecision && ev.at == to {
			continue
		}
		if queue == nil || ev.before(next) {
			next, queue = ev, &t.queue
		}
	}
	if queue == nil {
		return scheduled{}, false
	}
	heap.Pop(queue)
	return next, true
}

func (s *simulation) advance(to int) {
	if s.started && to > s.now && len(s.actors) > 0 {
		s.actors[s.active].startOrdinaryAI()
	}
	s.capture()
	for {
		ev, ok := s.next(to)
		if !ok {
			s.moveTo(to)
			return
		}
		s.moveTo(ev.at)
		ev.run()
		s.capture()
	}
}

func (s *simulation) moveTo(to int) {
	if to == s.now {
		return
	}
	s.advanceReserveCharges(to)
	s.now = to
}
