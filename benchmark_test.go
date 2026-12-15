// Copyright (c) 2025 Michael D Henderson. All rights reserved.

package hexg_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/maloquacious/hexg"
)

// Benchmarks use b.Loop, which keeps the loop body's results alive, so the
// compiler cannot eliminate calls whose return values are discarded.
//
//	go test -run '^$' -bench . -benchmem

var (
	benchA = hexg.NewHex(3, -7)
	benchB = hexg.NewHex(-12, 5)
)

func benchLayouts() []struct {
	name   string
	layout hexg.Layout
} {
	size, origin := hexg.Point{X: 10, Y: 10}, hexg.Point{X: 200, Y: 150}
	return []struct {
		name   string
		layout hexg.Layout
	}{
		{name: "pointy", layout: hexg.NewLayout(hexg.OddR, size, origin)},
		{name: "flat", layout: hexg.NewLayout(hexg.EvenQ, size, origin)},
	}
}

// --- Hex arithmetic ---

func BenchmarkNewHex(b *testing.B) {
	for b.Loop() {
		hexg.NewHex(3, -7)
	}
}

func BenchmarkHex_Add(b *testing.B) {
	for b.Loop() {
		benchA.Add(benchB)
	}
}

func BenchmarkHex_Distance(b *testing.B) {
	for b.Loop() {
		benchA.Distance(benchB)
	}
}

func BenchmarkHex_Compare(b *testing.B) {
	for b.Loop() {
		benchA.Compare(benchB)
	}
}

func BenchmarkHex_Neighbor(b *testing.B) {
	for b.Loop() {
		benchA.Neighbor(4)
	}
}

func BenchmarkHex_DiagonalNeighbor(b *testing.B) {
	for b.Loop() {
		benchA.DiagonalNeighbor(4)
	}
}

func BenchmarkHex_RotateLeft(b *testing.B) {
	for b.Loop() {
		benchA.RotateLeft()
	}
}

func BenchmarkFractionalHex_Round(b *testing.B) {
	f := hexg.NewFractionalHex(1.4, -3.7, 2.3)
	for b.Loop() {
		f.Round()
	}
}

// --- Lines, rings, and spirals ---

func BenchmarkHex_LineDraw(b *testing.B) {
	for _, n := range []int{10, 100, 1000} {
		end := hexg.NewHex(n, -n/2)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			for b.Loop() {
				hexg.Hex{}.LineDraw(end)
			}
		})
	}
}

func BenchmarkHex_LineDrawNudged(b *testing.B) {
	for _, n := range []int{10, 100, 1000} {
		end := hexg.NewHex(n, -n/2)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			for b.Loop() {
				hexg.Hex{}.LineDrawNudged(end)
			}
		})
	}
}

func BenchmarkHex_Ring(b *testing.B) {
	for _, radius := range []int{1, 10, 100} {
		b.Run(fmt.Sprintf("radius=%d", radius), func(b *testing.B) {
			for b.Loop() {
				benchA.Ring(radius)
			}
		})
	}
}

func BenchmarkHex_Spiral(b *testing.B) {
	for _, radius := range []int{1, 10, 50, 100} {
		b.Run(fmt.Sprintf("radius=%d", radius), func(b *testing.B) {
			for b.Loop() {
				benchA.Spiral(radius)
			}
		})
	}
}

// --- Offset coordinates ---

func BenchmarkLayout_CubeToOffset(b *testing.B) {
	for _, l := range benchLayouts() {
		b.Run(l.name, func(b *testing.B) {
			for b.Loop() {
				l.layout.CubeToOffset(benchA)
			}
		})
	}
}

func BenchmarkLayout_OffsetToCube(b *testing.B) {
	oc := hexg.NewOffsetCoord(17, 9)
	for _, l := range benchLayouts() {
		b.Run(l.name, func(b *testing.B) {
			for b.Loop() {
				l.layout.OffsetToCube(oc)
			}
		})
	}
}

// --- Screen conversion ---

func BenchmarkLayout_HexToPixel(b *testing.B) {
	for _, l := range benchLayouts() {
		b.Run(l.name, func(b *testing.B) {
			for b.Loop() {
				l.layout.HexToPixel(benchA)
			}
		})
	}
}

func BenchmarkLayout_PixelToHexRounded(b *testing.B) {
	p := hexg.Point{X: 317.4, Y: -82.9}
	for _, l := range benchLayouts() {
		b.Run(l.name, func(b *testing.B) {
			for b.Loop() {
				l.layout.PixelToHexRounded(p)
			}
		})
	}
}

func BenchmarkLayout_PolygonCorners(b *testing.B) {
	for _, l := range benchLayouts() {
		b.Run(l.name, func(b *testing.B) {
			for b.Loop() {
				l.layout.PolygonCorners(benchA)
			}
		})
	}
}

// --- Grid generators ---

func BenchmarkLayout_Hexagon(b *testing.B) {
	layout := hexg.NewLayout(hexg.OddR, hexg.Point{}, hexg.Point{})
	for _, radius := range []int{5, 25, 50, 100} {
		b.Run(fmt.Sprintf("radius=%d", radius), func(b *testing.B) {
			for b.Loop() {
				layout.Hexagon(radius)
			}
		})
	}
}

func BenchmarkLayout_ParallelogramQR(b *testing.B) {
	layout := hexg.NewLayout(hexg.OddR, hexg.Point{}, hexg.Point{})
	for _, n := range []int{10, 50, 200} {
		b.Run(fmt.Sprintf("%dx%d", n, n), func(b *testing.B) {
			for b.Loop() {
				layout.ParallelogramQR(0, 0, n-1, n-1)
			}
		})
	}
}

func BenchmarkLayout_BoundingBox(b *testing.B) {
	hexes := benchA.Spiral(25)
	for _, l := range benchLayouts() {
		b.Run(l.name, func(b *testing.B) {
			for b.Loop() {
				l.layout.BoundingBox(hexes...)
			}
		})
	}
}

func BenchmarkLayout_Rectangle(b *testing.B) {
	for _, l := range benchLayouts() {
		for _, n := range []int{10, 50, 200} {
			b.Run(fmt.Sprintf("%s/%dx%d", l.name, n, n), func(b *testing.B) {
				for b.Loop() {
					l.layout.Rectangle(0, n-1, 0, n-1)
				}
			})
		}
	}
}

func BenchmarkHexSet_Sorted(b *testing.B) {
	layout := hexg.NewLayout(hexg.OddR, hexg.Point{}, hexg.Point{})
	for _, radius := range []int{5, 25, 100} {
		set := layout.Hexagon(radius)
		b.Run(fmt.Sprintf("radius=%d", radius), func(b *testing.B) {
			for b.Loop() {
				set.Sorted()
			}
		})
	}
}

func BenchmarkHexSet_SortedFast(b *testing.B) {
	layout := hexg.NewLayout(hexg.OddR, hexg.Point{}, hexg.Point{})
	for _, radius := range []int{5, 25, 100} {
		set := layout.Hexagon(radius)
		b.Run(fmt.Sprintf("radius=%d", radius), func(b *testing.B) {
			for b.Loop() {
				set.SortedFast()
			}
		})
	}
}

// --- Edges and vertices ---

func BenchmarkHex_Edges(b *testing.B) {
	for b.Loop() {
		benchA.Edges()
	}
}

func BenchmarkHex_Vertices(b *testing.B) {
	for b.Loop() {
		benchA.Vertices()
	}
}

func BenchmarkEdgeBetween(b *testing.B) {
	n := benchA.Neighbor(2)
	for b.Loop() {
		hexg.EdgeBetween(benchA, n)
	}
}

func BenchmarkEdge_Continuations(b *testing.B) {
	e := benchA.Edge(1)
	for b.Loop() {
		e.Continuations()
	}
}

func BenchmarkVertex_Edges(b *testing.B) {
	v := benchA.Vertex(3)
	for b.Loop() {
		v.Edges()
	}
}

// --- Bearings ---

func BenchmarkLayout_BearingBetween(b *testing.B) {
	for _, l := range benchLayouts() {
		for _, tc := range []struct {
			name   string
			target hexg.Hex
		}{
			{name: "adjacent", target: benchA.Neighbor(1)},
			{name: "nonadjacent", target: benchA.Neighbor(1).Neighbor(1)},
		} {
			b.Run(l.name+"/"+tc.name, func(b *testing.B) {
				for b.Loop() {
					l.layout.BearingBetween(benchA, tc.target)
				}
			})
		}
	}
}

// --- Cylinder ---

func benchCylinder(b *testing.B) hexg.Cylinder {
	b.Helper()
	c, err := hexg.NewCylinder(hexg.NewLayout(hexg.OddQ, hexg.Point{}, hexg.Point{}), 256, 128)
	if err != nil {
		b.Fatal(err)
	}
	return c
}

func BenchmarkCylinder_Normalize(b *testing.B) {
	c := benchCylinder(b)
	far, _ := c.HexAt(255)
	far = far.Add(hexg.NewHex(1000, -500))
	for b.Loop() {
		c.Normalize(far)
	}
}

func BenchmarkCylinder_Distance(b *testing.B) {
	c := benchCylinder(b)
	west, _ := c.HexAt(64*256 + 2)
	east, _ := c.HexAt(64*256 + 253)
	for b.Loop() {
		c.Distance(west, east)
	}
}

func BenchmarkCylinder_Neighbors(b *testing.B) {
	c := benchCylinder(b)
	h, _ := c.HexAt(64*256 + 255)
	for b.Loop() {
		c.Neighbors(h)
	}
}

func BenchmarkCylinder_LineDraw(b *testing.B) {
	c := benchCylinder(b)
	west, _ := c.HexAt(10*256 + 5)
	east, _ := c.HexAt(100*256 + 250)
	for b.Loop() {
		c.LineDraw(west, east)
	}
}

func BenchmarkCylinder_Spiral(b *testing.B) {
	c := benchCylinder(b)
	h, _ := c.HexAt(64*256 + 255)
	for _, radius := range []int{1, 10, 50} {
		b.Run(fmt.Sprintf("radius=%d", radius), func(b *testing.B) {
			for b.Loop() {
				c.Spiral(h, radius)
			}
		})
	}
}

func BenchmarkCylinder_Ring(b *testing.B) {
	c := benchCylinder(b)
	h, _ := c.HexAt(64*256 + 255)
	for _, radius := range []int{1, 10, 50} {
		b.Run(fmt.Sprintf("radius=%d", radius), func(b *testing.B) {
			for b.Loop() {
				c.Ring(h, radius)
			}
		})
	}
}

// --- Serialization ---

func BenchmarkHex_String(b *testing.B) {
	for b.Loop() {
		_ = benchA.String()
	}
}

func BenchmarkHex_ConciseString(b *testing.B) {
	for b.Loop() {
		benchA.ConciseString()
	}
}

func BenchmarkHex_MarshalJSON(b *testing.B) {
	for b.Loop() {
		if _, err := json.Marshal(benchA); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEdge_ConciseString(b *testing.B) {
	e := benchA.Edge(1)
	for b.Loop() {
		e.ConciseString()
	}
}

func BenchmarkEdge_MarshalJSON(b *testing.B) {
	e := benchA.Edge(1)
	for b.Loop() {
		if _, err := json.Marshal(e); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHex_UnmarshalJSON(b *testing.B) {
	data := []byte(`"+3-7+4"`)
	for b.Loop() {
		var h hexg.Hex
		if err := json.Unmarshal(data, &h); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHex_Scan(b *testing.B) {
	for b.Loop() {
		var h hexg.Hex
		if err := h.Scan("+3-7+4"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseEdge(b *testing.B) {
	s := benchA.Edge(1).ConciseString()
	for b.Loop() {
		if _, err := hexg.ParseEdge(s); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseVertex(b *testing.B) {
	s := benchA.Vertex(4).ConciseString()
	for b.Loop() {
		if _, err := hexg.ParseVertex(s); err != nil {
			b.Fatal(err)
		}
	}
}
