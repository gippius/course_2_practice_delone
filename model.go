package main

const (
	canvasWidth  = 800.0
	canvasHeight = 600.0
	pointCount   = 20
	epsilon      = 1e-9
	debugSuper   = false
)

type Point struct {
	X, Y float64
}

type Edge struct {
	A, B Point
}

type Triangle struct {
	A, B, C Point
}

type VoronoiCell struct {
	Site    Point
	Polygon []Point
	Fill    string
}

type VisualState struct {
	Triangles    []Triangle
	Points       []Point
	InsertPoint  *Point
	BadTriangles []Triangle
	Boundary     []Edge
	Cells        []VoronoiCell
	Voronoi      []Edge
	Super        [3]Point
}
