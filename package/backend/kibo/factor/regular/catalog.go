// Package regular registers the selectable grades of ordinary kibo factors.
package regular

import (
	"maple/combat"
	"maple/kibo/factor/regular/xingfen"
	"maple/kibo/factor/regular/youxian"
)

func Catalog() map[string]combat.Factor {
	cards := make(map[string]combat.Factor)
	for _, grades := range [][]combat.Factor{xingfen.Definitions, youxian.Definitions} {
		for _, def := range grades {
			cards[def.ID] = def
		}
	}
	return cards
}
