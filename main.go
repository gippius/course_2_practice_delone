package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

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

type VisualState struct {
	Triangles    []Triangle
	Points       []Point
	InsertPoint  *Point
	BadTriangles []Triangle
	Boundary     []Edge
	Super        [3]Point
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("1. Сгенерировать")
		fmt.Println("0. Выход")
		fmt.Print("> ")

		choice, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintf(os.Stderr, "ошибка ввода: %v\n", err)
			return
		}

		switch strings.TrimSpace(choice) {
		case "1":
			if err := generate(); err != nil {
				fmt.Fprintf(os.Stderr, "ошибка генерации: %v\n", err)
			}
		case "0":
			return
		default:
			fmt.Println("Неизвестный пункт меню")
		}
	}
}

func generate() error {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	points := randomPoints(pointCount, canvasWidth, canvasHeight, rng)
	reportDir, err := createReportDir()
	if err != nil {
		return err
	}

	step := 1
	superTriangle := createSuperTriangle(canvasWidth, canvasHeight)
	superVertices := [3]Point{superTriangle.A, superTriangle.B, superTriangle.C}
	if err := saveStep(reportDir, step, "points", VisualState{
		Points:    points,
		Triangles: nil,
		Super:     superVertices,
	}); err != nil {
		return err
	}
	step++

	var stepErr error
	triangles := triangulate(points, func(name string, state VisualState) error {
		state.Points = points
		state.Super = superVertices
		if err := saveStep(reportDir, step, name, state); err != nil {
			stepErr = err
			return err
		}
		step++
		return nil
	})
	if stepErr != nil {
		return stepErr
	}
	if err := saveStep(reportDir, step, "final", VisualState{
		Triangles: triangles,
		Points:    points,
		Super:     superVertices,
	}); err != nil {
		return err
	}

	fmt.Printf("SVG-шаги сохранены в %s\n", reportDir)
	return nil
}

func triangulate(points []Point, onStep func(name string, state VisualState) error) []Triangle {
	superTriangle := createSuperTriangle(canvasWidth, canvasHeight)
	triangles := []Triangle{superTriangle}

	for _, p := range points {
		if onStep != nil {
			if err := onStep("insert_point", VisualState{
				Triangles:   append([]Triangle(nil), triangles...),
				InsertPoint: &p,
			}); err != nil {
				return nil
			}
		}

		badTriangles := findBadTriangles(triangles, p)
		if onStep != nil {
			if err := onStep("bad_triangles", VisualState{
				Triangles:    append([]Triangle(nil), triangles...),
				InsertPoint:  &p,
				BadTriangles: append([]Triangle(nil), badTriangles...),
			}); err != nil {
				return nil
			}
		}

		boundary := buildBoundary(badTriangles)
		if onStep != nil {
			if err := onStep("boundary", VisualState{
				Triangles:    append([]Triangle(nil), triangles...),
				InsertPoint:  &p,
				BadTriangles: append([]Triangle(nil), badTriangles...),
				Boundary:     append([]Edge(nil), boundary...),
			}); err != nil {
				return nil
			}
		}

		triangles = rebuildTriangulation(triangles, badTriangles, boundary, p)
		if onStep != nil {
			if err := onStep("new_triangles", VisualState{
				Triangles:   append([]Triangle(nil), triangles...),
				InsertPoint: &p,
			}); err != nil {
				return nil
			}
		}
	}

	return removeSuperTriangleTriangles(triangles, superTriangle)
}

func randomPoints(count int, width, height float64, rng *rand.Rand) []Point {
	points := make([]Point, count)
	for i := range points {
		points[i] = Point{
			X: 40 + rng.Float64()*(width-80),
			Y: 40 + rng.Float64()*(height-80),
		}
	}
	return points
}

func createReportDir() (string, error) {
	dir := filepath.Join("reports", time.Now().Format("2006-01-02_15-04-05-000"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func saveStep(reportDir string, step int, name string, state VisualState) error {
	fileName := fmt.Sprintf("%02d_%s.svg", step, name)
	fullPath := filepath.Join(reportDir, fileName)
	return os.WriteFile(fullPath, []byte(buildSVG(state)), 0o644)
}

func orient(a, b, c Point) float64 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

func inCircle(a, b, c, p Point) bool {
	if orient(a, b, c) < 0 {
		b, c = c, b
	}

	ax := a.X - p.X
	ay := a.Y - p.Y
	bx := b.X - p.X
	by := b.Y - p.Y
	cx := c.X - p.X
	cy := c.Y - p.Y

	det := (ax*ax+ay*ay)*(bx*cy-by*cx) -
		(bx*bx+by*by)*(ax*cy-ay*cx) +
		(cx*cx+cy*cy)*(ax*by-ay*bx)

	return det > 1e-9
}

func createSuperTriangle(width, height float64) Triangle {
	return Triangle{
		A: Point{X: -10 * width, Y: -10 * height},
		B: Point{X: 10 * width, Y: -10 * height},
		C: Point{X: width / 2, Y: 10 * height},
	}
}

func findBadTriangles(triangles []Triangle, p Point) []Triangle {
	var bad []Triangle
	for _, t := range triangles {
		if inCircle(t.A, t.B, t.C, p) {
			bad = append(bad, t)
		}
	}
	return bad
}

func buildBoundary(badTriangles []Triangle) []Edge {
	var allEdges []Edge
	for _, t := range badTriangles {
		for _, edge := range triangleEdges(t) {
			allEdges = append(allEdges, normalizeEdge(edge))
		}
	}

	var boundary []Edge
	for _, edge := range allEdges {
		count := 0
		for _, other := range allEdges {
			if sameEdge(edge, other) {
				count++
			}
		}
		if count != 1 {
			continue
		}

		alreadyAdded := false
		for _, existing := range boundary {
			if sameEdge(edge, existing) {
				alreadyAdded = true
				break
			}
		}
		if !alreadyAdded {
			boundary = append(boundary, edge)
		}
	}

	sort.Slice(boundary, func(i, j int) bool {
		if !almostEqual(boundary[i].A.X, boundary[j].A.X) {
			return boundary[i].A.X < boundary[j].A.X
		}
		if !almostEqual(boundary[i].A.Y, boundary[j].A.Y) {
			return boundary[i].A.Y < boundary[j].A.Y
		}
		if !almostEqual(boundary[i].B.X, boundary[j].B.X) {
			return boundary[i].B.X < boundary[j].B.X
		}
		return boundary[i].B.Y < boundary[j].B.Y
	})

	return boundary
}

func rebuildTriangulation(triangles, badTriangles []Triangle, boundary []Edge, p Point) []Triangle {
	badSet := make(map[string]struct{}, len(badTriangles))
	for _, t := range badTriangles {
		badSet[triangleKey(t)] = struct{}{}
	}

	var result []Triangle
	for _, t := range triangles {
		if _, exists := badSet[triangleKey(t)]; !exists {
			result = append(result, t)
		}
	}

	for _, edge := range boundary {
		newTriangle := Triangle{A: edge.A, B: edge.B, C: p}
		if orient(newTriangle.A, newTriangle.B, newTriangle.C) < 0 {
			newTriangle.B, newTriangle.C = newTriangle.C, newTriangle.B
		}
		result = append(result, newTriangle)
	}

	return result
}

func removeSuperTriangleTriangles(triangles []Triangle, super Triangle) []Triangle {
	superVertices := [3]Point{super.A, super.B, super.C}
	var filtered []Triangle
	for _, t := range triangles {
		if hasSuperVertex(t, superVertices) {
			continue
		}
		filtered = append(filtered, t)
	}
	return filtered
}

func triangleEdges(t Triangle) []Edge {
	return []Edge{
		{A: t.A, B: t.B},
		{A: t.B, B: t.C},
		{A: t.C, B: t.A},
	}
}

func normalizeEdge(edge Edge) Edge {
	a, b := edge.A, edge.B
	if pointLess(b, a) {
		a, b = b, a
	}
	return Edge{A: a, B: b}
}

func buildSVG(state VisualState) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">`,
		canvasWidth, canvasHeight, canvasWidth, canvasHeight,
	))
	builder.WriteString(`<rect width="100%" height="100%" fill="white"/>`)

	for _, t := range state.Triangles {
		if !debugSuper && hasSuperVertex(t, state.Super) {
			continue
		}
		builder.WriteString(svgTriangle(t, "#444444", 1.2))
	}
	for _, t := range state.BadTriangles {
		if !debugSuper && hasSuperVertex(t, state.Super) {
			continue
		}
		builder.WriteString(svgTriangle(t, "#d62828", 2.0))
	}
	for _, edge := range state.Boundary {
		if !debugSuper && edgeTouchesSuper(edge, state.Super) {
			continue
		}
		builder.WriteString(svgLine(edge.A, edge.B, "#1d3557", 3.5))
	}
	for _, p := range state.Points {
		builder.WriteString(svgPoint(p, "#111111", 3.5))
	}
	if state.InsertPoint != nil {
		builder.WriteString(svgPoint(*state.InsertPoint, "#ff7f11", 6.0))
		builder.WriteString(svgCircle(*state.InsertPoint, 10.0, "#ff7f11", 1.5, "none"))
	}

	builder.WriteString(`</svg>`)
	return builder.String()
}

func svgTriangle(t Triangle, color string, width float64) string {
	return svgLine(t.A, t.B, color, width) +
		svgLine(t.B, t.C, color, width) +
		svgLine(t.C, t.A, color, width)
}

func svgLine(a, b Point, color string, width float64) string {
	return fmt.Sprintf(
		`<line x1="%.3f" y1="%.3f" x2="%.3f" y2="%.3f" stroke="%s" stroke-width="%.2f"/>`,
		a.X, a.Y, b.X, b.Y, color, width,
	)
}

func svgPoint(p Point, color string, radius float64) string {
	return svgCircle(p, radius, color, 1, color)
}

func svgCircle(p Point, radius float64, stroke string, strokeWidth float64, fill string) string {
	return fmt.Sprintf(
		`<circle cx="%.3f" cy="%.3f" r="%.3f" stroke="%s" stroke-width="%.2f" fill="%s"/>`,
		p.X, p.Y, radius, stroke, strokeWidth, fill,
	)
}

func triangleKey(t Triangle) string {
	points := []Point{t.A, t.B, t.C}
	sort.Slice(points, func(i, j int) bool {
		return pointLess(points[i], points[j])
	})
	return fmt.Sprintf("%s|%s|%s", pointKey(points[0]), pointKey(points[1]), pointKey(points[2]))
}

func edgeKey(edge Edge) string {
	return fmt.Sprintf("%s|%s", pointKey(edge.A), pointKey(edge.B))
}

func pointKey(p Point) string {
	return fmt.Sprintf("%.6f:%.6f", p.X, p.Y)
}

func pointLess(a, b Point) bool {
	if !almostEqual(a.X, b.X) {
		return a.X < b.X
	}
	return a.Y < b.Y
}

func containsVertex(t Triangle, p Point) bool {
	return samePoint(t.A, p) || samePoint(t.B, p) || samePoint(t.C, p)
}

func samePoint(a, b Point) bool {
	return almostEqual(a.X, b.X) && almostEqual(a.Y, b.Y)
}

func sameEdge(a, b Edge) bool {
	na := normalizeEdge(a)
	nb := normalizeEdge(b)
	return samePoint(na.A, nb.A) && samePoint(na.B, nb.B)
}

func hasSuperVertex(t Triangle, super [3]Point) bool {
	return containsVertex(t, super[0]) || containsVertex(t, super[1]) || containsVertex(t, super[2])
}

func edgeTouchesSuper(edge Edge, super [3]Point) bool {
	return samePoint(edge.A, super[0]) || samePoint(edge.A, super[1]) || samePoint(edge.A, super[2]) ||
		samePoint(edge.B, super[0]) || samePoint(edge.B, super[1]) || samePoint(edge.B, super[2])
}

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < epsilon
}
