// Package progression handles character multipliers with verified linear growth.
package progression

// Percentages returns twelve display percentages for skills that gain 10% of
// the level-one value per level. Nonlinear skills keep their own tables.
func Percentages(base float64) []float64 {
	values := make([]float64, 12)
	for i := range values {
		values[i] = base * float64(10+i) / 10
	}
	return values
}

// Ratio converts a level-one percentage to the attack ratio at the given level.
func Ratio(base float64, level int) float64 {
	return base * float64(9+max(1, level)) / 1000
}
