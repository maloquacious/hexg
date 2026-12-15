// Copyright (c) 2025 Michael D Henderson. All rights reserved.

// Package hexg implements hex grids in the style of the Red Blob Games blog
// https://www.redblobgames.com/grids/hexagons/ and
// https://www.redblobgames.com/grids/hexagons/implementation.html.
package hexg

import (
	"cmp"
	"slices"
)

// NewHex returns a Hex initialized from axial coordinates.
//
// The supported coordinate domain requires q, r, and the derived s to each be
// between negative and positive half the platform's maximum int, inclusive.
// On a 64-bit platform, that bound is 2^62 - 1. NewHex does not enforce this
// domain.
func NewHex(q, r int) Hex { // Axial constructor
	return Hex{q: q, r: r, s: -q - r}
}

// Hex stores the q, r, and s coordinates, which satisfy q + r + s = 0.
//
// Supported coordinates are symmetric about the origin: each coordinate must
// be between negative and positive half the platform's maximum int, inclusive.
// On a 64-bit platform, that bound is 2^62 - 1. Construction does not enforce
// this domain, and Add, Subtract, Multiply, and Scale may produce coordinates
// outside it.
type Hex struct {
	q, r, s int
}

// Q returns the q coordinate.
func (h Hex) Q() int { return h.q }

// R returns the r coordinate.
func (h Hex) R() int { return h.r }

// S returns the s coordinate.
func (h Hex) S() int { return h.s }

// QRS returns all three coordinates.
func (h Hex) QRS() (int, int, int) { return h.q, h.r, h.s }

// Equals returns true if the two hexes have the same coordinates.
func (h Hex) Equals(b Hex) bool {
	return h.q == b.q && h.r == b.r && h.s == b.s
}

// NotEquals returns true if the two hexes have different coordinates.
func (h Hex) NotEquals(b Hex) bool {
	return !h.Equals(b)
}

// Compare orders hexes by r, then q. It returns -1 if h sorts before b,
// +1 if h sorts after b, and 0 if they are the same hex.
//
// The order is row-major for pointy-top layouts (r is the row) and matches the
// natural index of a dense array, so it is the order to reach for when pinning
// golden vectors. It is part of the API: it will not change.
//
// s needs no tie-break because it is derived from q and r, so (r, q) is
// already a total order on Hex.
//
// The signature fits slices.SortFunc and cmp.Compare directly:
//
//	slices.SortFunc(hexes, Hex.Compare)
func (h Hex) Compare(b Hex) int {
	if h.r != b.r {
		if h.r < b.r {
			return -1
		}
		return +1
	}
	if h.q != b.q {
		if h.q < b.q {
			return -1
		}
		return +1
	}
	return 0
}

// Add returns the sum of two hexes.
func (h Hex) Add(b Hex) Hex {
	return Hex{q: h.q + b.q, r: h.r + b.r, s: h.s + b.s}
}

// Subtract returns the difference of two hexes.
func (h Hex) Subtract(b Hex) Hex {
	return Hex{q: h.q - b.q, r: h.r - b.r, s: h.s - b.s}
}

// Multiply returns a Hex scaled by an integer.
func (h Hex) Multiply(k int) Hex {
	return Hex{q: h.q * k, r: h.r * k, s: h.s * k}
}

// Length is the distance from the origin to the hex.
func (h Hex) Length() int {
	return max(abs(h.q), abs(h.r), abs(h.s))
}

// Distance between two hexes is the length of the line between them.
func (h Hex) Distance(b Hex) int {
	return h.Subtract(b).Length()
}

var directionVectors = [6]Hex{
	{1, 0, -1}, {1, -1, 0}, {0, -1, 1},
	{-1, 0, 1}, {-1, 1, 0}, {0, 1, -1},
}

// DirectionVector returns the unit vector for a hex direction.
// Direction must be in the range 0..5. Panics on invalid input.
func DirectionVector(direction int) Hex {
	return directionVectors[direction]
}

// Neighbor returns the hex that is one step away in the given direction.
// Direction is coerced to the range 0..5.
func (h Hex) Neighbor(direction int) Hex {
	direction = (6 + (direction % 6)) % 6
	return h.Add(DirectionVector(direction))
}

// Lerp returns the linear interpolation of points on the line between two hexes
func (h Hex) Lerp(b Hex, t float64) FractionalHex {
	return FractionalHex{
		q: lerp(float64(h.q), float64(b.q), t),
		r: lerp(float64(h.r), float64(b.r), t),
		s: lerp(float64(h.s), float64(b.s), t),
	}
}

// LineDraw returns the set of hexes on the line between two hexes.
func (h Hex) LineDraw(b Hex) []Hex {
	return h.lineDraw(b, false)
}

// LineDrawNudged returns the set of hexes on the line between two hexes,
// with nudging to push points on an edge in a consistent direction.
func (h Hex) LineDrawNudged(b Hex) []Hex {
	return h.lineDraw(b, true)
}

func (h Hex) lineDraw(b Hex, withNudge bool) []Hex {
	N := h.Distance(b)
	var results []Hex
	var step float64
	if N == 0 {
		step = 1.0
	} else {
		step = 1.0 / float64(N)
	}
	if withNudge {
		aNudge := FractionalHex{q: float64(h.q) + 1e-6, r: float64(h.r) + 1e-6, s: float64(h.s) - 2e-6}
		bNudge := FractionalHex{q: float64(b.q) + 1e-6, r: float64(b.r) + 1e-6, s: float64(b.s) - 2e-6}
		for i := 0; i <= N; i++ {
			results = append(results, aNudge.Lerp(bNudge, step*float64(i)).Round())
		}
		return results
	}
	for i := 0; i <= N; i++ {
		results = append(results, h.Lerp(b, step*float64(i)).Round())
	}
	return results
}

// HexSet is a set of hexes.
type HexSet map[Hex]struct{}

// Sorted returns the set's hexes in Compare order: by r, then q.
//
// Go randomizes map iteration, so ranging a HexSet directly gives a different
// order every run. Sorted is the deterministic alternative, for callers whose
// results depend on the order they visit hexes in.
//
// The result is a fresh slice, empty and non-nil for an empty or nil set.
//
// Sorted allocates only the result slice. SortedFast returns the same order
// faster but needs about twice the memory, which matters on large sets: for
// a radius-1000 hexagon, Sorted takes about 560 ms and 72 MB per call.
func (s HexSet) Sorted() []Hex {
	hexes := make([]Hex, 0, len(s))
	for h := range s {
		hexes = append(hexes, h)
	}
	slices.SortFunc(hexes, Hex.Compare)
	return hexes
}

// SortedFast returns the set's hexes in the same order as Sorted, about 1.6
// to 2 times faster, at the cost of about twice the memory: it groups hexes
// by row in a second slice before sorting each row. For a radius-1000
// hexagon it takes about 330 ms and 144 MB per call. Use Sorted when memory
// matters more than speed.
//
// The result is a fresh slice, empty and non-nil for an empty or nil set.
func (s HexSet) SortedFast() []Hex {
	hexes := make([]Hex, 0, len(s))
	rMin, rMax := 0, 0
	for h := range s {
		if len(hexes) == 0 || h.r < rMin {
			rMin = h.r
		}
		if len(hexes) == 0 || h.r > rMax {
			rMax = h.r
		}
		hexes = append(hexes, h)
	}
	// rMax - rMin cannot overflow inside the supported coordinate domain.
	// A sparse set spread over many rows would need a huge count array,
	// so it takes the plain comparison sort instead.
	rows := rMax - rMin + 1
	if len(hexes) < 2 || rows > 4*len(hexes) {
		slices.SortFunc(hexes, Hex.Compare)
		return hexes
	}

	// Counting sort on r: after the prefix sum, ends[i] is where row i
	// starts; placing each hex advances it, leaving it where row i ends.
	ends := make([]int, rows)
	for _, h := range hexes {
		ends[h.r-rMin]++
	}
	start := 0
	for i, n := range ends {
		ends[i] = start
		start += n
	}
	sorted := make([]Hex, len(hexes))
	for _, h := range hexes {
		sorted[ends[h.r-rMin]] = h
		ends[h.r-rMin]++
	}
	start = 0
	for _, end := range ends {
		slices.SortFunc(sorted[start:end], func(a, b Hex) int { return cmp.Compare(a.q, b.q) })
		start = end
	}
	return sorted
}

// RotateLeft shifts the q, r, and s coordinates.
// The effect depends on the layout.
func (h Hex) RotateLeft() Hex {
	return Hex{q: -h.s, r: -h.q, s: -h.r}
}

// RotateRight shifts the q, r, and s coordinates.
// The effect depends on the layout.
func (h Hex) RotateRight() Hex {
	return Hex{q: -h.r, r: -h.s, s: -h.q}
}

var diagonalDirectionVectors = [6]Hex{
	{2, -1, -1}, {1, -2, 1}, {-1, -1, 2},
	{-2, 1, 1}, {-1, 2, -1}, {1, 1, -2},
}

// DiagonalDirectionVector returns the unit vector for a diagonal hex direction.
// Direction is coerced to the range 0..5.
func DiagonalDirectionVector(direction int) Hex {
	direction = (6 + (direction % 6)) % 6
	return diagonalDirectionVectors[direction]
}

// DiagonalNeighbor returns the hex that is one diagonal step away in the given direction.
// Direction is coerced to the range 0..5.
func (h Hex) DiagonalNeighbor(direction int) Hex {
	return h.Add(DiagonalDirectionVector(direction))
}

// ReflectQ reflects the hex across the Q axis.
func (h Hex) ReflectQ() Hex {
	return Hex{q: h.q, r: h.s, s: h.r}
}

// ReflectR reflects the hex across the R axis.
func (h Hex) ReflectR() Hex {
	return Hex{q: h.s, r: h.r, s: h.q}
}

// ReflectS reflects the hex across the S axis.
func (h Hex) ReflectS() Hex {
	return Hex{q: h.r, r: h.q, s: h.s}
}

// Scale returns a Hex scaled by an integer factor.
// This is an alias for Multiply for API consistency.
func (h Hex) Scale(factor int) Hex {
	return h.Multiply(factor)
}

// Ring returns all hexes at exactly the given radius from the center hex.
// Returns a single-element slice containing the center if radius is 0.
// Panics if radius is negative.
func (h Hex) Ring(radius int) []Hex {
	if radius < 0 {
		panic("radius must be non-negative")
	}
	if radius == 0 {
		return []Hex{h}
	}
	results := make([]Hex, 0, 6*radius)
	hex := h.Add(DirectionVector(4).Multiply(radius))
	for i := 0; i < 6; i++ {
		for j := 0; j < radius; j++ {
			results = append(results, hex)
			hex = hex.Neighbor(i)
		}
	}
	return results
}

// Spiral returns all hexes within the given radius from the center hex,
// starting from the center and spiraling outward.
// Panics if radius is negative.
func (h Hex) Spiral(radius int) []Hex {
	if radius < 0 {
		panic("radius must be non-negative")
	}
	// Size the result up front and walk each ring in place, in the same
	// order as Ring, instead of appending a temporary slice per ring.
	results := make([]Hex, 1, 1+3*radius*(radius+1))
	results[0] = h
	for k := 1; k <= radius; k++ {
		hex := h.Add(DirectionVector(4).Multiply(k))
		for _, d := range directionVectors {
			for j := 0; j < k; j++ {
				results = append(results, hex)
				hex = hex.Add(d)
			}
		}
	}
	return results
}
