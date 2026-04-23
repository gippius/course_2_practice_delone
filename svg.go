package main

import (
	"fmt"
	"strings"
)

// buildSVG преобразует состояние алгоритма в SVG-документ.
func buildSVG(state VisualState) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf(
		"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%.0f\" height=\"%.0f\" viewBox=\"0 0 %.0f %.0f\">\n",
		canvasWidth, canvasHeight, canvasWidth, canvasHeight,
	))
	builder.WriteString("  <rect width=\"100%\" height=\"100%\" fill=\"white\"/>\n")

	for _, cell := range state.Cells {
		builder.WriteString(svgPolygon(cell.Polygon, cell.Fill, "#f8fafc", 1.25, 0.78))
	}

	for _, edge := range uniqueTriangleEdges(state.Triangles, state.Super, !debugSuper) {
		builder.WriteString(svgLine(edge.A, edge.B, "#444444", 1.2))
	}
	for _, edge := range uniqueTriangleEdges(state.BadTriangles, state.Super, !debugSuper) {
		builder.WriteString(svgLine(edge.A, edge.B, "#d62828", 2.0))
	}
	for _, edge := range state.Boundary {
		if !debugSuper && edgeTouchesSuper(edge, state.Super) {
			continue
		}
		builder.WriteString(svgLine(edge.A, edge.B, "#1d3557", 3.5))
	}
	for _, edge := range uniqueEdges(state.Voronoi) {
		builder.WriteString(svgLine(edge.A, edge.B, "#2a9d8f", 2.2))
	}
	for _, point := range state.Points {
		builder.WriteString(svgPoint(point, "#111111", 3.5))
	}
	if state.InsertPoint != nil {
		builder.WriteString(svgPoint(*state.InsertPoint, "#ff7f11", 6.0))
		builder.WriteString(svgCircle(*state.InsertPoint, 10.0, "#ff7f11", 1.5, "none"))
	}

	builder.WriteString("</svg>\n")
	return builder.String()
}

// uniqueTriangleEdges собирает уникальные рёбра набора треугольников.
func uniqueTriangleEdges(triangles []Triangle, super [3]Point, hideSuper bool) []Edge {
	var edges []Edge
	for _, triangle := range triangles {
		if hideSuper && hasSuperVertex(triangle, super) {
			continue
		}
		edges = append(edges, triangleEdges(triangle)...)
	}
	return uniqueEdges(edges)
}

// svgLine формирует SVG-элемент линии.
func svgLine(a, b Point, color string, width float64) string {
	return fmt.Sprintf(
		"  <line x1=\"%.3f\" y1=\"%.3f\" x2=\"%.3f\" y2=\"%.3f\" stroke=\"%s\" stroke-width=\"%.2f\"/>\n",
		a.X, a.Y, b.X, b.Y, color, width,
	)
}

// svgPoint формирует SVG-элемент точки.
func svgPoint(point Point, color string, radius float64) string {
	return svgCircle(point, radius, color, 1, color)
}

// svgCircle формирует SVG-элемент окружности.
func svgCircle(point Point, radius float64, stroke string, strokeWidth float64, fill string) string {
	return fmt.Sprintf(
		"  <circle cx=\"%.3f\" cy=\"%.3f\" r=\"%.3f\" stroke=\"%s\" stroke-width=\"%.2f\" fill=\"%s\"/>\n",
		point.X, point.Y, radius, stroke, strokeWidth, fill,
	)
}

// svgPolygon формирует SVG-элемент многоугольника.
func svgPolygon(points []Point, fill string, stroke string, strokeWidth float64, opacity float64) string {
	var serialized strings.Builder
	for index, point := range points {
		if index > 0 {
			serialized.WriteByte(' ')
		}
		serialized.WriteString(fmt.Sprintf("%.3f,%.3f", point.X, point.Y))
	}

	return fmt.Sprintf(
		"  <polygon points=\"%s\" fill=\"%s\" fill-opacity=\"%.2f\" stroke=\"%s\" stroke-width=\"%.2f\"/>\n",
		serialized.String(), fill, opacity, stroke, strokeWidth,
	)
}
