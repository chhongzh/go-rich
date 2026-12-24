package ratio

import (
	"math"
	"math/big"
)

// RatioEdge is the Go equivalent of the Edge protocol in _ratio.py: any object
// that defines an edge (such as a Layout child).
//
// In Python, Edge has defaults size=None, ratio=1, minimum_size=1. Go's zero
// values are used for those defaults: a nil Size means "yet to be determined",
// Ratio 0 means 1 and MinimumSize 0 means 1.
type RatioEdge struct { //nolint:revive // established public API name
	// Size is the fixed size of the edge, or nil for yet to be determined.
	Size *int
	// Ratio is the fraction of remaining space to allocate (default 1).
	Ratio int
	// MinimumSize is the smallest size the edge may shrink to (default 1).
	MinimumSize int
}

func (e RatioEdge) ratio() int {
	if e.Ratio == 0 {
		return 1
	}
	return e.Ratio
}

func (e RatioEdge) minimumSize() int {
	if e.MinimumSize == 0 {
		return 1
	}
	return e.MinimumSize
}

// RatioResolve divides total space to satisfy size, ratio, and minimum_size
// constraints.
//
// The returned list of integers should add up to total in most cases, unless it
// is impossible to satisfy all the constraints. For instance, if there are two
// edges with a minimum size of 20 each and total is 30 then the returned list
// will be greater than total. In practice, this would mean that a Layout object
// would clip the rows that would overflow the screen height.
func RatioResolve(total int, edges []RatioEdge) []int { //nolint:revive // established public API name
	// Size of edge or nil for yet to be determined.
	sizes := make([]*int, len(edges))
	for index, edge := range edges {
		if edge.Size != nil && *edge.Size != 0 {
			size := *edge.Size
			sizes[index] = &size
		}
	}

	// While any edges haven't been calculated.
	for hasUnresolvedEdge(sizes) {
		// Get flexible edges and index to map these back on to sizes list.
		flexibleEdges := make([]int, 0, len(edges))
		for index, size := range sizes {
			if size == nil {
				flexibleEdges = append(flexibleEdges, index)
			}
		}
		// Remaining space in total.
		used := 0
		for _, size := range sizes {
			if size != nil {
				used += *size
			}
		}
		remaining := total - used
		if remaining <= 0 {
			// No room for flexible edges.
			result := make([]int, len(edges))
			for index, edge := range edges {
				if sizes[index] == nil {
					result[index] = edge.minimumSize()
				} else {
					result[index] = *sizes[index]
				}
			}
			return result
		}
		// Calculate number of characters in a ratio portion (exact rational).
		ratioTotal := 0
		for _, index := range flexibleEdges {
			ratioTotal += edges[index].ratio()
		}
		portion := big.NewRat(int64(remaining), int64(ratioTotal))

		// If any edges will be less than their minimum, replace size with the minimum.
		fixed := false
		for _, index := range flexibleEdges {
			edge := edges[index]
			share := new(big.Rat).Mul(portion, big.NewRat(int64(edge.ratio()), 1))
			if share.Cmp(new(big.Rat).SetInt64(int64(edge.minimumSize()))) <= 0 {
				size := edge.minimumSize()
				sizes[index] = &size
				// New fixed size will invalidate calculations, so repeat.
				fixed = true
				break
			}
		}
		if fixed {
			continue
		}

		// Distribute flexible space and compensate for rounding error.
		// Since edge sizes can only be integers we need to add the remainder
		// to the following line.
		remainder := new(big.Rat)
		for _, index := range flexibleEdges {
			edge := edges[index]
			value := new(big.Rat).Mul(portion, new(big.Rat).SetInt64(int64(edge.ratio())))
			value.Add(value, remainder)
			quotient, mod := floorDivMod(value.Num(), value.Denom())
			size := int(quotient.Int64())
			sizes[index] = &size
			remainder = new(big.Rat).SetFrac(mod, value.Denom())
		}
		break
	}
	// Sizes now contains integers only.
	result := make([]int, len(sizes))
	for index, size := range sizes {
		result[index] = *size
	}
	return result
}

func hasUnresolvedEdge(sizes []*int) bool {
	for _, size := range sizes {
		if size == nil {
			return true
		}
	}
	return false
}

// floorDivMod computes the Python-style divmod(num, den) for positive den:
// quotient = floor(num/den), mod = num - quotient*den (0 <= mod < den).
func floorDivMod(num, den *big.Int) (quotient, mod *big.Int) {
	quotient = new(big.Int)
	mod = new(big.Int)
	quotient.QuoRem(num, den, mod)
	if mod.Sign() < 0 {
		quotient.Sub(quotient, big.NewInt(1))
		mod.Add(mod, den)
	}
	return quotient, mod
}

// RatioReduce divides an integer total in to parts based on ratios.
//
// ratios is a list of integer ratios, maximums a list of maximum values for
// each slot and values a list of values. Every element of result is
// value - distributed, where distributed is the share of total.
func RatioReduce(total int, ratios []int, maximums []int, values []int) []int { //nolint:revive // established public API name
	count := len(ratios)
	if len(maximums) < count {
		count = len(maximums)
	}
	effectiveRatios := make([]int, count)
	for index := 0; index < count; index++ {
		if maximums[index] != 0 {
			effectiveRatios[index] = ratios[index]
		}
	}
	totalRatio := 0
	for _, ratio := range effectiveRatios {
		totalRatio += ratio
	}
	if totalRatio == 0 {
		return append(make([]int, 0, len(values)), values...)
	}
	if len(values) < count {
		count = len(values)
	}
	totalRemaining := total
	result := make([]int, 0, count)
	for index := 0; index < count; index++ {
		ratio := effectiveRatios[index]
		maximum := maximums[index]
		value := values[index]
		if ratio != 0 && totalRatio > 0 {
			// Python's round() is round-half-to-even.
			rounded := int(math.RoundToEven(float64(ratio*totalRemaining) / float64(totalRatio)))
			distributed := rounded
			if maximum < distributed {
				distributed = maximum
			}
			result = append(result, value-distributed)
			totalRemaining -= distributed
			totalRatio -= ratio
		} else {
			result = append(result, value)
		}
	}
	return result
}

// RatioDistribute distributes an integer total in to parts based on ratios.
//
// ratios is a list of integer ratios and minimums an optional list of minimum
// values for each slot (either omitted, nil, or passed as a slice). The result
// is guaranteed to sum to total.
func RatioDistribute(total int, ratios []int, minimums ...[]int) []int { //nolint:revive // established public API name
	hasMinimums := len(minimums) > 0 && minimums[0] != nil
	var mins []int
	if hasMinimums {
		mins = minimums[0]
	}

	effectiveRatios := ratios
	if hasMinimums && len(mins) > 0 {
		count := len(ratios)
		if len(mins) < count {
			count = len(mins)
		}
		effectiveRatios = make([]int, count)
		for index := 0; index < count; index++ {
			if mins[index] != 0 {
				effectiveRatios[index] = ratios[index]
			}
		}
	}
	totalRatio := 0
	for _, ratio := range effectiveRatios {
		totalRatio += ratio
	}
	if totalRatio <= 0 {
		panic("Sum of ratios must be > 0")
	}

	totalRemaining := total
	distributedTotal := make([]int, 0, len(effectiveRatios))
	var slotMinimums []int
	if hasMinimums {
		slotMinimums = mins
	} else {
		slotMinimums = make([]int, len(effectiveRatios))
	}
	count := len(effectiveRatios)
	if len(slotMinimums) < count {
		count = len(slotMinimums)
	}
	for index := 0; index < count; index++ {
		ratio := effectiveRatios[index]
		minimum := slotMinimums[index]
		var distributed int
		if totalRatio > 0 {
			share := int(math.Ceil(float64(ratio*totalRemaining) / float64(totalRatio)))
			distributed = share
			if minimum > distributed {
				distributed = minimum
			}
		} else {
			distributed = totalRemaining
		}
		distributedTotal = append(distributedTotal, distributed)
		totalRatio -= ratio
		totalRemaining -= distributed
	}
	return distributedTotal
}
