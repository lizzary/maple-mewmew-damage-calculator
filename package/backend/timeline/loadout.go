package timeline

import (
	"strings"

	"maple/combat"
)

// KiboLoadout equips a single member and sums its kibo's loadout effects, the
// static bonuses KiboBaseStats adds to the kibo's base panel before any battle,
// by source: an effect's key up to its second dot, so "initial.<id>" and
// "flash.<id>" name the kibo's factors. Each sum holds only the fields
// KiboBaseStats reads; clients apply them as it does.
func KiboLoadout(registry combat.Registry, build combat.Build) (map[string]combat.Stats, error) {
	s, err := newSimulation(registry, Request{Team: []combat.Build{build}}, false)
	if err != nil {
		return nil, err
	}
	a := s.actors[0]
	sums := map[string]combat.Stats{}
	for _, e := range a.buffs {
		if !a.kiboLoadout(e) {
			continue
		}
		source := e.Key
		if parts := strings.SplitN(e.Key, ".", 3); len(parts) > 1 {
			source = parts[0] + "." + parts[1]
		}
		sum := sums[source]
		addKiboLoadout(&sum, e.Buff)
		sums[source] = sum
	}
	return sums, nil
}
