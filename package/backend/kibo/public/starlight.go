package public

import "fmt"

// Starlight tracks the 星光 trait shared by 落星猫 and 流光烬灭星喵.
type Starlight struct {
	startMS, spentPeriod int
}

func (s *Starlight) Start(now int) {
	s.startMS = now
	s.spentPeriod = 0
}

// Fire spends all charges. Gaining a charge follows the battle clock, even off field.
func (s *Starlight) Fire(now int) (bolts int, label string) {
	period := (now - s.startMS) / 20000
	charges := min(2, period-s.spentPeriod)
	s.spentPeriod = period
	bolts = 6 * (1 + charges)
	return bolts, fmt.Sprintf("星光·%d枚星光弹", bolts)
}
