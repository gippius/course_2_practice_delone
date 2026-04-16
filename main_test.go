package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGeneratedReportSatisfiesDelaunayCriterion(t *testing.T) {
	before, err := listReportDirs()
	if err != nil {
		t.Fatalf("list reports before generate: %v", err)
	}

	if err := generate(); err != nil {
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

	finalSVG, err := readFinalSVG(reportDir)
	if err != nil {
		t.Fatalf("read final svg: %v", err)
	}

	lineCount := strings.Count(finalSVG, "<line ")
	expectedLines := len(triangles) * 3
	if lineCount != expectedLines {
		t.Fatalf("final svg line count mismatch: got %d, want %d", lineCount, expectedLines)
	}
}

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

func containsPoint(points []Point, target Point) bool {
	for _, point := range points {
		if samePoint(point, target) {
			return true
		}
	}
	return false
}

type errString string

func (e errString) Error() string {
	return string(e)
}
