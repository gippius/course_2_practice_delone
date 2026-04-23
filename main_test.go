package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"testing"
)

// TestGeneratedReportSatisfiesDelaunayCriterion проверяет корректность триангуляции и итогового SVG.
func TestGeneratedReportSatisfiesDelaunayCriterion(t *testing.T) {
	before, err := listReportDirs()
	if err != nil {
		t.Fatalf("list reports before generate: %v", err)
	}

	if _, err := generate(); err != nil {
		t.Fatalf("generate report: %v", err)
	}

	after, err := listReportDirs()
	if err != nil {
		t.Fatalf("list reports after generate: %v", err)
	}

	reportDir, err := newestReportDir(before, after)
	if err != nil {
		t.Fatalf("find generated report: %v", err)
	}

	points, err := parsePointsSVG(filepath.Join(reportDir, "01_points.svg"))
	if err != nil {
		t.Fatalf("parse points svg: %v", err)
	}
	if len(points) != pointCount {
		t.Fatalf("expected %d points in report, got %d", pointCount, len(points))
	}

	triangles := triangulate(points, nil)
	if err := validateDelaunay(points, triangles); err != nil {
		t.Fatalf("delaunay validation failed: %v", err)
	}
	voronoi := buildVoronoiEdges(triangles, canvasWidth, canvasHeight)
	if len(voronoi) == 0 {
		t.Fatal("voronoi diagram is empty")
	}
	if err := validateUniqueEdges(voronoi); err != nil {
		t.Fatalf("voronoi uniqueness validation failed: %v", err)
	}

	finalSVG, err := readFinalSVG(reportDir)
	if err != nil {
		t.Fatalf("read final svg: %v", err)
	}

	edges, err := parseLinesSVG(finalSVG)
	if err != nil {
		t.Fatalf("parse final svg lines: %v", err)
	}

	lineCount := len(edges)
	expectedLines := len(voronoi)
	if lineCount != expectedLines {
		t.Fatalf("final svg line count mismatch: got %d, want %d", lineCount, expectedLines)
	}
	if err := validateEdgesInsideCanvas(edges, canvasWidth, canvasHeight); err != nil {
		t.Fatalf("final svg contains out-of-bounds line: %v", err)
	}
}

// listReportDirs возвращает список каталогов с сохранёнными отчётами.
func listReportDirs() ([]string, error) {
	entries, err := os.ReadDir("reports")
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, filepath.Join("reports", entry.Name()))
		}
	}
	return dirs, nil
}

// newestReportDir находит новый каталог отчёта, созданный во время теста.
func newestReportDir(before, after []string) (string, error) {
	var created []string
	for _, dir := range after {
		if !slices.Contains(before, dir) {
			created = append(created, dir)
		}
	}
	if len(created) == 0 {
		return "", os.ErrNotExist
	}
	slices.Sort(created)
	return created[len(created)-1], nil
}

// parsePointsSVG извлекает точки из SVG-файла по координатам окружностей.
func parsePointsSVG(path string) ([]Point, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	re := regexp.MustCompile(`<circle[^>]*cx="([^"]+)"[^>]*cy="([^"]+)"[^>]*fill="#111111"`)
	matches := re.FindAllStringSubmatch(string(data), -1)
	points := make([]Point, 0, len(matches))
	for _, match := range matches {
		x, err := strconv.ParseFloat(match[1], 64)
		if err != nil {
			return nil, err
		}
		y, err := strconv.ParseFloat(match[2], 64)
		if err != nil {
			return nil, err
		}
		points = append(points, Point{X: x, Y: y})
	}
	return points, nil
}

// readFinalSVG читает финальный SVG-файл из каталога отчёта.
func readFinalSVG(reportDir string) (string, error) {
	matches, err := filepath.Glob(filepath.Join(reportDir, "*_final.svg"))
	if err != nil {
		return "", err
	}
	if len(matches) != 1 {
		return "", os.ErrNotExist
	}

	data, err := os.ReadFile(matches[0])
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// parseLinesSVG извлекает рёбра из SVG-файла по элементам line.
func parseLinesSVG(svg string) ([]Edge, error) {
	re := regexp.MustCompile(`<line[^>]*x1="([^"]+)"[^>]*y1="([^"]+)"[^>]*x2="([^"]+)"[^>]*y2="([^"]+)"`)
	matches := re.FindAllStringSubmatch(svg, -1)
	edges := make([]Edge, 0, len(matches))
	for _, match := range matches {
		x1, err := strconv.ParseFloat(match[1], 64)
		if err != nil {
			return nil, err
		}
		y1, err := strconv.ParseFloat(match[2], 64)
		if err != nil {
			return nil, err
		}
		x2, err := strconv.ParseFloat(match[3], 64)
		if err != nil {
			return nil, err
		}
		y2, err := strconv.ParseFloat(match[4], 64)
		if err != nil {
			return nil, err
		}
		edges = append(edges, Edge{
			A: Point{X: x1, Y: y1},
			B: Point{X: x2, Y: y2},
		})
	}
	return edges, nil
}

// validateDelaunay проверяет, что итоговая триангуляция удовлетворяет критерию Делоне.
func validateDelaunay(points []Point, triangles []Triangle) error {
	for _, triangle := range triangles {
		if almostEqual(orient(triangle.A, triangle.B, triangle.C), 0) {
			return errString("degenerate triangle found")
		}

		for _, vertex := range []Point{triangle.A, triangle.B, triangle.C} {
			if !containsPoint(points, vertex) {
				return errString("triangle contains point outside input set")
			}
		}

		for _, point := range points {
			if samePoint(point, triangle.A) || samePoint(point, triangle.B) || samePoint(point, triangle.C) {
				continue
			}
			if inCircle(triangle.A, triangle.B, triangle.C, point) {
				return errString("point lies inside circumcircle of final triangle")
			}
		}
	}
	return nil
}

// containsPoint проверяет принадлежность точки исходному набору.
func containsPoint(points []Point, target Point) bool {
	for _, point := range points {
		if samePoint(point, target) {
			return true
		}
	}
	return false
}

// validateUniqueEdges проверяет отсутствие нулевых и повторяющихся рёбер.
func validateUniqueEdges(edges []Edge) error {
	seen := make(map[string]struct{}, len(edges))
	for _, edge := range edges {
		if samePoint(edge.A, edge.B) {
			return errString("zero-length edge found")
		}
		key := edgeKey(normalizeEdge(edge))
		if _, exists := seen[key]; exists {
			return errString("duplicate edge found")
		}
		seen[key] = struct{}{}
	}
	return nil
}

// validateEdgesInsideCanvas проверяет, что все концы рёбер лежат внутри холста.
func validateEdgesInsideCanvas(edges []Edge, width, height float64) error {
	for _, edge := range edges {
		for _, point := range []Point{edge.A, edge.B} {
			if point.X < -epsilon || point.X > width+epsilon || point.Y < -epsilon || point.Y > height+epsilon {
				return errString("edge endpoint outside canvas")
			}
		}
	}
	return nil
}

type errString string

// Error преобразует строковый тип ошибки к интерфейсу error.
func (e errString) Error() string {
	return string(e)
}
