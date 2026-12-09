package timeline

import (
	"container/heap"
	"maple/combat"
)

// Advance directly between occupied milliseconds. Expirations precede ticks
// at the same time, then callbacks run in registration order, then the action.
type scheduled struct {
	at, priority, seq int
	run               func()
}
type eventQueue []scheduled

func (q eventQueue) Len() int { return len(q) }
func (q eventQueue) Less(i, j int) bool {
	a, b := q[i], q[j]
	if a.at != b.at {
		return a.at < b.at
	}
	if a.priority != b.priority {
		return a.priority < b.priority
	}
	return a.seq < b.seq
}
func (q eventQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *eventQueue) Push(v any)   { *q = append(*q, v.(scheduled)) }
func (q *eventQueue) Pop() any {
	n := len(*q) - 1
	v := (*q)[n]
	(*q)[n] = scheduled{}
	*q = (*q)[:n]
	return v
}
func (s *simulation) schedule(ms, priority int, callback func()) {
	s.serial++
	heap.Push(&s.queue, scheduled{s.now + ms, priority, s.serial, callback})
}
func (a *actor) After(ms int, callback func(combat.Context)) {
	if ms <= 0 {
		callback(a)
		return
	}
	a.schedule(ms, 1, func() { callback(a) })
}
func (a *actor) AtExpiry(ms int, callback func(combat.Context)) {
	a.schedule(ms, 0, func() { callback(a) })
}
func (s *simulation) advance(to int) {
	s.capture()
	for len(s.queue) > 0 && s.queue[0].at <= to {
		ev := heap.Pop(&s.queue).(scheduled)
		s.now = ev.at
		ev.run()
		s.capture()
	}
	s.now = to
}
