package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// generate выполняет полный цикл построения и сохранения отчёта.
func generate() (string, error) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	points := randomPoints(pointCount, canvasWidth, canvasHeight, rng)

	reportDir, err := createReportDir()
	if err != nil {
		return "", err
	}

	superTriangle := createSuperTriangle(canvasWidth, canvasHeight)
	superVertices := [3]Point{superTriangle.A, superTriangle.B, superTriangle.C}

	step := 1
	if err := saveStep(
		reportDir, step, "points", VisualState{
			Points: points,
			Super:  superVertices,
		},
	); err != nil {
		return "", err
	}
	step++

	var stepErr error
	// Шаги сохраняются по мере построения, чтобы отчёт показывал ход алгоритма.
	triangles := triangulate(
		points, func(name string, state VisualState) error {
			state.Points = points
			state.Super = superVertices

			if err := saveStep(reportDir, step, name, state); err != nil {
				stepErr = err
				return err
			}

			step++
			return nil
		},
	)
	if stepErr != nil {
		return "", stepErr
	}

	finalPath := filepath.Join(reportDir, fmt.Sprintf("%02d_final.svg", step))
	if err := saveStep(
		reportDir, step, "final", VisualState{
			Points:  points,
			Cells:   buildVoronoiCells(points, canvasWidth, canvasHeight),
			Voronoi: buildVoronoiEdges(triangles, canvasWidth, canvasHeight),
			Super:   superVertices,
		},
	); err != nil {
		return "", err
	}

	fmt.Printf("SVG steps saved to %s\n", reportDir)
	return finalPath, nil
}

// randomPoints генерирует набор случайных точек внутри рабочей области.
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

// createReportDir создаёт каталог для очередного отчёта.
func createReportDir() (string, error) {
	dir := filepath.Join("reports", time.Now().Format("2006-01-02_15-04-05-000"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// saveStep сохраняет состояние алгоритма в отдельный SVG-файл.
func saveStep(reportDir string, step int, name string, state VisualState) error {
	fileName := fmt.Sprintf("%02d_%s.svg", step, name)
	fullPath := filepath.Join(reportDir, fileName)
	return os.WriteFile(fullPath, []byte(buildSVG(state)), 0o644)
}

// clearReports удаляет все ранее сгенерированные отчёты из каталога reports.
func clearReports() error {
	entries, err := os.ReadDir("reports")
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, entry := range entries {
		targetPath := filepath.Join("reports", entry.Name())
		if err := os.RemoveAll(targetPath); err != nil {
			return err
		}
	}

	return nil
}

// openFile открывает файл в приложении, назначенном системой по умолчанию.
func openFile(path string) error {
	cmd := exec.Command("cmd", "/c", "start", "", path)
	return cmd.Start()
}
