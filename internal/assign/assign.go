// Package assign finds minimum-cost one-to-one assignments.
package assign

import "math"

// Assign returns a column for each row, or -1 when there are fewer columns than rows.
// The rectangular Hungarian algorithm takes O(n²m) time for n <= m.
func Assign(cost [][]float64) []int {
	if len(cost) == 0 {
		return nil
	}
	n, m := len(cost), len(cost[0])
	result := make([]int, n)
	for i := range result {
		result[i] = -1
	}
	if m == 0 {
		return result
	}
	transposed := n > m
	if transposed {
		n, m = m, n
	}
	value := func(i, j int) float64 {
		if transposed {
			return cost[j][i]
		}
		return cost[i][j]
	}
	u, v := make([]float64, n+1), make([]float64, m+1)
	p, way := make([]int, m+1), make([]int, m+1)
	for i := 1; i <= n; i++ {
		p[0] = i
		j0 := 0
		minimum := make([]float64, m+1)
		used := make([]bool, m+1)
		for j := 1; j <= m; j++ {
			minimum[j] = math.Inf(1)
		}
		for {
			used[j0] = true
			i0, j1, delta := p[j0], 0, math.Inf(1)
			for j := 1; j <= m; j++ {
				if !used[j] {
					current := value(i0-1, j-1) - u[i0] - v[j]
					if current < minimum[j] {
						minimum[j] = current
						way[j] = j0
					}
					if minimum[j] < delta {
						delta = minimum[j]
						j1 = j
					}
				}
			}
			for j := 0; j <= m; j++ {
				if used[j] {
					u[p[j]] += delta
					v[j] -= delta
				} else {
					minimum[j] -= delta
				}
			}
			j0 = j1
			if p[j0] == 0 {
				break
			}
		}
		for {
			j1 := way[j0]
			p[j0] = p[j1]
			j0 = j1
			if j0 == 0 {
				break
			}
		}
	}
	for j := 1; j <= m; j++ {
		if p[j] != 0 {
			if transposed {
				result[j-1] = p[j] - 1
			} else {
				result[p[j]-1] = j - 1
			}
		}
	}
	return result
}
