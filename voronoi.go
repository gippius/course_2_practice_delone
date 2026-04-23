package main

import "math"

type delaunayEdgeFan struct {
	edge      Edge
	neighbors []Triangle
}

// buildVoronoiEdges строит рёбра диаграммы Вороного по триангуляции Делоне.
func buildVoronoiEdges(triangles []Triangle, width, height float64) []Edge {
	adjacency := buildDelaunayEdgeFans(triangles)
	voronoi := make([]Edge, 0, len(adjacency))

	for _, fan := range adjacency {
		edge, ok := buildVoronoiEdge(fan, width, height)
		if ok && !samePoint(edge.A, edge.B) {
			voronoi = append(voronoi, edge)
		}
	}

	return uniqueEdges(voronoi)
}

// buildVoronoiCells строит многоугольники ячеек Вороного по определению через полуплоскости.
func buildVoronoiCells(points []Point, width, height float64) []VoronoiCell {
	cells := make([]VoronoiCell, 0, len(points))
	for index, site := range points {
		polygon := canvasPolygon(width, height)
		for otherIndex, other := range points {
			if index == otherIndex {
				continue
			}
			polygon = clipPolygonByBisector(polygon, site, other)
			if len(polygon) == 0 {
				break
			}
		}
		if len(polygon) == 0 {
			continue
		}
		cells = append(cells, VoronoiCell{
			Site:    site,
			Polygon: polygon,
			Fill:    cellFill(index),
		})
	}
	return cells
}

// buildDelaunayEdgeFans собирает для каждого ребра Делоне список соседних треугольников.
func buildDelaunayEdgeFans(triangles []Triangle) map[string]*delaunayEdgeFan {
	adjacency := make(map[string]*delaunayEdgeFan)

	for _, triangle := range triangles {
		for _, edge := range triangleEdges(triangle) {
			normalized := normalizeEdge(edge)
			key := edgeKey(normalized)

			if adjacency[key] == nil {
				adjacency[key] = &delaunayEdgeFan{edge: normalized}
			}
			adjacency[key].neighbors = append(adjacency[key].neighbors, triangle)
		}
	}

	return adjacency
}

// buildVoronoiEdge выбирает способ построения ребра Вороного по типу ребра Делоне.
func buildVoronoiEdge(fan *delaunayEdgeFan, width, height float64) (Edge, bool) {
	switch len(fan.neighbors) {
	case 2:
		return buildInnerVoronoiEdge(fan.neighbors[0], fan.neighbors[1], width, height)
	case 1:
		return buildHullVoronoiEdge(fan.edge, fan.neighbors[0], width, height)
	default:
		return Edge{}, false
	}
}

// buildInnerVoronoiEdge строит внутреннее ребро между центрами соседних треугольников.
func buildInnerVoronoiEdge(left, right Triangle, width, height float64) (Edge, bool) {
	a, okA := circumcenter(left)
	b, okB := circumcenter(right)
	if !okA || !okB || samePoint(a, b) {
		return Edge{}, false
	}

	return clipSegmentToCanvas(Edge{A: a, B: b}, width, height)
}

// buildHullVoronoiEdge строит луч Вороного для ребра на выпуклой оболочке.
func buildHullVoronoiEdge(delaunayEdge Edge, triangle Triangle, width, height float64) (Edge, bool) {
	center, ok := circumcenter(triangle)
	if !ok {
		return Edge{}, false
	}

	opposite, ok := oppositePoint(triangle, delaunayEdge)
	if !ok {
		return Edge{}, false
	}

	direction := outwardNormal(delaunayEdge, opposite)
	return clipRayToCanvas(center, direction, width, height)
}

// canvasPolygon возвращает прямоугольник холста в виде многоугольника.
func canvasPolygon(width, height float64) []Point {
	return []Point{
		{X: 0, Y: 0},
		{X: width, Y: 0},
		{X: width, Y: height},
		{X: 0, Y: height},
	}
}

// clipPolygonByBisector отсекает многоугольник серединным перпендикуляром двух точек.
func clipPolygonByBisector(polygon []Point, site, other Point) []Point {
	if len(polygon) == 0 {
		return nil
	}

	var clipped []Point
	for i := range polygon {
		current := polygon[i]
		next := polygon[(i+1)%len(polygon)]

		currentInside := isCloserToSite(current, site, other)
		nextInside := isCloserToSite(next, site, other)

		switch {
		case currentInside && nextInside:
			clipped = append(clipped, next)
		case currentInside && !nextInside:
			if intersection, ok := bisectorIntersection(current, next, site, other); ok {
				clipped = append(clipped, intersection)
			}
		case !currentInside && nextInside:
			if intersection, ok := bisectorIntersection(current, next, site, other); ok {
				clipped = append(clipped, intersection)
			}
			clipped = append(clipped, next)
		}
	}

	return deduplicatePolygonPoints(clipped)
}

// isCloserToSite проверяет, ближе ли точка к текущему сайту, чем к соседнему.
func isCloserToSite(point, site, other Point) bool {
	return squaredDistance(point, site) <= squaredDistance(point, other)+epsilon
}

// bisectorIntersection находит пересечение отрезка с серединным перпендикуляром.
func bisectorIntersection(a, b, site, other Point) (Point, bool) {
	ab := Point{X: b.X - a.X, Y: b.Y - a.Y}
	normal := Point{X: other.X - site.X, Y: other.Y - site.Y}
	constant := (other.X*other.X + other.Y*other.Y - site.X*site.X - site.Y*site.Y) / 2

	numerator := constant - (normal.X*a.X + normal.Y*a.Y)
	denominator := normal.X*ab.X + normal.Y*ab.Y
	if almostEqual(denominator, 0) {
		return Point{}, false
	}

	t := numerator / denominator
	return Point{
		X: a.X + t*ab.X,
		Y: a.Y + t*ab.Y,
	}, true
}

// deduplicatePolygonPoints удаляет повторяющиеся соседние вершины многоугольника.
func deduplicatePolygonPoints(polygon []Point) []Point {
	if len(polygon) == 0 {
		return nil
	}

	result := make([]Point, 0, len(polygon))
	for _, point := range polygon {
		if len(result) > 0 && samePoint(result[len(result)-1], point) {
			continue
		}
		result = append(result, point)
	}

	if len(result) > 1 && samePoint(result[0], result[len(result)-1]) {
		result = result[:len(result)-1]
	}

	return result
}

// squaredDistance возвращает квадрат расстояния между двумя точками.
func squaredDistance(a, b Point) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return dx*dx + dy*dy
}

// cellFill выбирает цвет заливки ячейки по индексу точки.
func cellFill(index int) string {
	palette := []string{
		"#dbeafe",
		"#fde2e4",
		"#e4f0d0",
		"#faedcd",
		"#d8e2dc",
		"#e9d8fd",
		"#cddafd",
		"#f8d5c4",
		"#d7f0e8",
		"#f6eac2",
	}
	return palette[index%len(palette)]
}

// clipRayToCanvas обрезает луч границами холста.
func clipRayToCanvas(origin, direction Point, width, height float64) (Edge, bool) {
	tMin := 0.0
	tMax := math.Inf(1)

	if !clipParametricBound(-direction.X, origin.X, &tMin, &tMax) {
		return Edge{}, false
	}
	if !clipParametricBound(direction.X, width-origin.X, &tMin, &tMax) {
		return Edge{}, false
	}
	if !clipParametricBound(-direction.Y, origin.Y, &tMin, &tMax) {
		return Edge{}, false
	}
	if !clipParametricBound(direction.Y, height-origin.Y, &tMin, &tMax) {
		return Edge{}, false
	}
	if tMax-tMin <= epsilon {
		return Edge{}, false
	}

	return Edge{
		A: clampPointToCanvas(pointOnRay(origin, direction, tMin), width, height),
		B: clampPointToCanvas(pointOnRay(origin, direction, tMax), width, height),
	}, true
}

// clipSegmentToCanvas обрезает отрезок границами холста.
func clipSegmentToCanvas(edge Edge, width, height float64) (Edge, bool) {
	tMin := 0.0
	tMax := 1.0
	direction := Point{
		X: edge.B.X - edge.A.X,
		Y: edge.B.Y - edge.A.Y,
	}

	if !clipParametricBound(-direction.X, edge.A.X, &tMin, &tMax) {
		return Edge{}, false
	}
	if !clipParametricBound(direction.X, width-edge.A.X, &tMin, &tMax) {
		return Edge{}, false
	}
	if !clipParametricBound(-direction.Y, edge.A.Y, &tMin, &tMax) {
		return Edge{}, false
	}
	if !clipParametricBound(direction.Y, height-edge.A.Y, &tMin, &tMax) {
		return Edge{}, false
	}
	if tMax-tMin <= epsilon {
		return Edge{}, false
	}

	return Edge{
		A: clampPointToCanvas(pointOnRay(edge.A, direction, tMin), width, height),
		B: clampPointToCanvas(pointOnRay(edge.A, direction, tMax), width, height),
	}, true
}

// clipParametricBound обновляет границы параметра при отсечении по Лиангу-Барски.
func clipParametricBound(p, q float64, tMin, tMax *float64) bool {
	if almostEqual(p, 0) {
		return q >= -epsilon
	}

	ratio := q / p
	if p < 0 {
		if ratio > *tMax+epsilon {
			return false
		}
		if ratio > *tMin {
			*tMin = ratio
		}
		return true
	}

	if ratio < *tMin-epsilon {
		return false
	}
	if ratio < *tMax {
		*tMax = ratio
	}
	return true
}

// pointOnRay вычисляет точку на луче или параметрической прямой.
func pointOnRay(origin, direction Point, t float64) Point {
	return Point{
		X: origin.X + t*direction.X,
		Y: origin.Y + t*direction.Y,
	}
}
