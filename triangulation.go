package main

import "sort"

// triangulate строит триангуляцию Делоне алгоритмом Боуэра-Уотсона.
func triangulate(points []Point, onStep func(name string, state VisualState) error) []Triangle {
	superTriangle := createSuperTriangle(canvasWidth, canvasHeight)
	triangles := []Triangle{superTriangle}

	for _, point := range points {
		if err := emitStep(onStep, "insert_point", VisualState{
			Triangles:   cloneTriangles(triangles),
			InsertPoint: pointRef(point),
		}); err != nil {
			return nil
		}

		badTriangles := findBadTriangles(triangles, point)
		if err := emitStep(onStep, "bad_triangles", VisualState{
			Triangles:    cloneTriangles(triangles),
			InsertPoint:  pointRef(point),
			BadTriangles: cloneTriangles(badTriangles),
		}); err != nil {
			return nil
		}

		cavityBoundary := buildCavityBoundary(badTriangles)
		if err := emitStep(onStep, "boundary", VisualState{
			Triangles:    cloneTriangles(triangles),
			InsertPoint:  pointRef(point),
			BadTriangles: cloneTriangles(badTriangles),
			Boundary:     cloneEdges(cavityBoundary),
		}); err != nil {
			return nil
		}

		triangles = rebuildTriangulation(triangles, badTriangles, cavityBoundary, point)
		if err := emitStep(onStep, "new_triangles", VisualState{
			Triangles:   cloneTriangles(triangles),
			InsertPoint: pointRef(point),
		}); err != nil {
			return nil
		}
	}

	return removeSuperTriangleTriangles(triangles, superTriangle)
}

// findBadTriangles ищет треугольники, чьи описанные окружности содержат новую точку.
func findBadTriangles(triangles []Triangle, point Point) []Triangle {
	var bad []Triangle
	for _, triangle := range triangles {
		if inCircle(triangle.A, triangle.B, triangle.C, point) {
			bad = append(bad, triangle)
		}
	}
	return bad
}

// buildCavityBoundary находит границу полости после удаления плохих треугольников.
func buildCavityBoundary(badTriangles []Triangle) []Edge {
	edgeCounts := make(map[string]int, len(badTriangles)*3)
	edgeByKey := make(map[string]Edge, len(badTriangles)*3)

	for _, triangle := range badTriangles {
		for _, edge := range triangleEdges(triangle) {
			normalized := normalizeEdge(edge)
			key := edgeKey(normalized)
			edgeCounts[key]++
			edgeByKey[key] = normalized
		}
	}

	boundary := make([]Edge, 0, len(edgeCounts))
	for key, count := range edgeCounts {
		if count == 1 {
			boundary = append(boundary, edgeByKey[key])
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

// rebuildTriangulation перестраивает полость, соединяя новую точку с её границей.
func rebuildTriangulation(triangles, badTriangles []Triangle, boundary []Edge, point Point) []Triangle {
	badSet := make(map[string]struct{}, len(badTriangles))
	for _, triangle := range badTriangles {
		badSet[triangleKey(triangle)] = struct{}{}
	}

	result := make([]Triangle, 0, len(triangles)-len(badTriangles)+len(boundary))
	for _, triangle := range triangles {
		if _, exists := badSet[triangleKey(triangle)]; exists {
			continue
		}
		result = append(result, triangle)
	}

	for _, edge := range boundary {
		newTriangle := Triangle{A: edge.A, B: edge.B, C: point}
		if orient(newTriangle.A, newTriangle.B, newTriangle.C) < 0 {
			newTriangle.B, newTriangle.C = newTriangle.C, newTriangle.B
		}
		result = append(result, newTriangle)
	}

	return result
}

// removeSuperTriangleTriangles удаляет вспомогательные треугольники супер-треугольника.
func removeSuperTriangleTriangles(triangles []Triangle, super Triangle) []Triangle {
	superVertices := [3]Point{super.A, super.B, super.C}
	filtered := make([]Triangle, 0, len(triangles))

	for _, triangle := range triangles {
		if hasSuperVertex(triangle, superVertices) {
			continue
		}
		filtered = append(filtered, triangle)
	}

	return filtered
}

// emitStep вызывает обработчик шага, если он задан.
func emitStep(onStep func(name string, state VisualState) error, name string, state VisualState) error {
	if onStep == nil {
		return nil
	}
	return onStep(name, state)
}

// cloneTriangles создаёт копию среза треугольников.
func cloneTriangles(triangles []Triangle) []Triangle {
	return append([]Triangle(nil), triangles...)
}

// cloneEdges создаёт копию среза рёбер.
func cloneEdges(edges []Edge) []Edge {
	return append([]Edge(nil), edges...)
}

// pointRef создаёт отдельный указатель на точку для визуализации шага.
func pointRef(point Point) *Point {
	p := point
	return &p
}
