package main

import (
	"fmt"
	"math"
	"sort"
)

// orient вычисляет ориентированную площадь треугольника по трём точкам.
func orient(a, b, c Point) float64 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

// inCircle проверяет, лежит ли точка внутри описанной окружности треугольника.
func inCircle(a, b, c, point Point) bool {
	if orient(a, b, c) < 0 {
		b, c = c, b
	}

	ax := a.X - point.X
	ay := a.Y - point.Y
	bx := b.X - point.X
	by := b.Y - point.Y
	cx := c.X - point.X
	cy := c.Y - point.Y

	determinant := (ax*ax+ay*ay)*(bx*cy-by*cx) -
		(bx*bx+by*by)*(ax*cy-ay*cx) +
		(cx*cx+cy*cy)*(ax*by-ay*bx)

	return determinant > epsilon
}

// createSuperTriangle строит большой вспомогательный треугольник вокруг рабочей области.
func createSuperTriangle(width, height float64) Triangle {
	return Triangle{
		A: Point{X: -10 * width, Y: -10 * height},
		B: Point{X: 10 * width, Y: -10 * height},
		C: Point{X: width / 2, Y: 10 * height},
	}
}

// triangleEdges возвращает три ребра треугольника.
func triangleEdges(triangle Triangle) []Edge {
	return []Edge{
		{A: triangle.A, B: triangle.B},
		{A: triangle.B, B: triangle.C},
		{A: triangle.C, B: triangle.A},
	}
}

// normalizeEdge задаёт канонический порядок концов ребра.
func normalizeEdge(edge Edge) Edge {
	a, b := edge.A, edge.B
	if pointLess(b, a) {
		a, b = b, a
	}
	return Edge{A: a, B: b}
}

// triangleKey формирует строковый ключ треугольника без учёта порядка вершин.
func triangleKey(triangle Triangle) string {
	points := []Point{triangle.A, triangle.B, triangle.C}
	sort.Slice(points, func(i, j int) bool {
		return pointLess(points[i], points[j])
	})

	return fmt.Sprintf("%s|%s|%s", pointKey(points[0]), pointKey(points[1]), pointKey(points[2]))
}

// edgeKey формирует строковый ключ ребра.
func edgeKey(edge Edge) string {
	return fmt.Sprintf("%s|%s", pointKey(edge.A), pointKey(edge.B))
}

// pointKey формирует строковый ключ точки.
func pointKey(point Point) string {
	return fmt.Sprintf("%.6f:%.6f", point.X, point.Y)
}

// pointLess задаёт порядок точек для сортировки.
func pointLess(a, b Point) bool {
	if !almostEqual(a.X, b.X) {
		return a.X < b.X
	}
	return a.Y < b.Y
}

// containsVertex проверяет, входит ли точка в число вершин треугольника.
func containsVertex(triangle Triangle, point Point) bool {
	return samePoint(triangle.A, point) || samePoint(triangle.B, point) || samePoint(triangle.C, point)
}

// samePoint сравнивает точки с учётом допустимой погрешности.
func samePoint(a, b Point) bool {
	return almostEqual(a.X, b.X) && almostEqual(a.Y, b.Y)
}

// sameEdge сравнивает два ребра без учёта направления обхода.
func sameEdge(a, b Edge) bool {
	normalizedA := normalizeEdge(a)
	normalizedB := normalizeEdge(b)
	return samePoint(normalizedA.A, normalizedB.A) && samePoint(normalizedA.B, normalizedB.B)
}

// hasSuperVertex проверяет, использует ли треугольник вершину супер-треугольника.
func hasSuperVertex(triangle Triangle, super [3]Point) bool {
	return containsVertex(triangle, super[0]) ||
		containsVertex(triangle, super[1]) ||
		containsVertex(triangle, super[2])
}

// edgeTouchesSuper проверяет, касается ли ребро супер-треугольника.
func edgeTouchesSuper(edge Edge, super [3]Point) bool {
	return samePoint(edge.A, super[0]) ||
		samePoint(edge.A, super[1]) ||
		samePoint(edge.A, super[2]) ||
		samePoint(edge.B, super[0]) ||
		samePoint(edge.B, super[1]) ||
		samePoint(edge.B, super[2])
}

// almostEqual сравнивает числа с плавающей точкой по epsilon.
func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < epsilon
}

// circumcenter вычисляет центр описанной окружности треугольника.
func circumcenter(triangle Triangle) (Point, bool) {
	d := 2 * (triangle.A.X*(triangle.B.Y-triangle.C.Y) +
		triangle.B.X*(triangle.C.Y-triangle.A.Y) +
		triangle.C.X*(triangle.A.Y-triangle.B.Y))
	if almostEqual(d, 0) {
		return Point{}, false
	}

	ax2ay2 := triangle.A.X*triangle.A.X + triangle.A.Y*triangle.A.Y
	bx2by2 := triangle.B.X*triangle.B.X + triangle.B.Y*triangle.B.Y
	cx2cy2 := triangle.C.X*triangle.C.X + triangle.C.Y*triangle.C.Y

	x := (ax2ay2*(triangle.B.Y-triangle.C.Y) +
		bx2by2*(triangle.C.Y-triangle.A.Y) +
		cx2cy2*(triangle.A.Y-triangle.B.Y)) / d
	y := (ax2ay2*(triangle.C.X-triangle.B.X) +
		bx2by2*(triangle.A.X-triangle.C.X) +
		cx2cy2*(triangle.B.X-triangle.A.X)) / d

	return Point{X: x, Y: y}, true
}

// oppositePoint возвращает вершину треугольника, не лежащую на заданном ребре.
func oppositePoint(triangle Triangle, edge Edge) (Point, bool) {
	for _, point := range []Point{triangle.A, triangle.B, triangle.C} {
		if !samePoint(point, edge.A) && !samePoint(point, edge.B) {
			return point, true
		}
	}
	return Point{}, false
}

// outwardNormal строит внешнюю нормаль к ребру относительно противоположной вершины.
func outwardNormal(edge Edge, opposite Point) Point {
	dx := edge.B.X - edge.A.X
	dy := edge.B.Y - edge.A.Y
	normal := Point{X: dy, Y: -dx}

	if orient(edge.A, edge.B, opposite) < 0 {
		normal = Point{X: -normal.X, Y: -normal.Y}
	}

	length := math.Hypot(normal.X, normal.Y)
	if almostEqual(length, 0) {
		return Point{}
	}

	return Point{X: normal.X / length, Y: normal.Y / length}
}

// uniqueEdges удаляет дубликаты рёбер и сортирует результат.
func uniqueEdges(edges []Edge) []Edge {
	seen := make(map[string]struct{}, len(edges))
	result := make([]Edge, 0, len(edges))

	for _, edge := range edges {
		normalized := normalizeEdge(edge)
		key := edgeKey(normalized)
		if _, exists := seen[key]; exists {
			continue
		}

		seen[key] = struct{}{}
		result = append(result, normalized)
	}

	sort.Slice(result, func(i, j int) bool {
		if !samePoint(result[i].A, result[j].A) {
			return pointLess(result[i].A, result[j].A)
		}
		return pointLess(result[i].B, result[j].B)
	})

	return result
}

// clampPointToCanvas ограничивает точку границами холста.
func clampPointToCanvas(point Point, width, height float64) Point {
	return Point{
		X: clamp(point.X, 0, width),
		Y: clamp(point.Y, 0, height),
	}
}

// clamp ограничивает число заданным диапазоном.
func clamp(value, minValue, maxValue float64) float64 {
	return math.Max(minValue, math.Min(maxValue, value))
}
