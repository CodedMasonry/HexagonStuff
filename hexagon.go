package main

import "math"

type ResourceType int

const (
	ResourceBrick ResourceType = iota
	ResourceWood
	ResourceWheat
	ResourceSheep
	ResourceOre
)

type Hexagon struct {
	X        int
	Y        int
	Resource ResourceType
	Lines    []*Line
	Vertices []*Vertex
}

func NewHexagon(x int, y int, resource ResourceType) Hexagon {

	return Hexagon{
		X:        x,
		Y:        y,
		Resource: resource,
	}
}

func calculateHexVertices(parentX int, parentY int, radius int) {
	vertices := make([]Vertex, 5)

	for i := range 5 {
		offsetX := float64(radius) * math.Cos(math.Pi/3.0*float64(i))
		offsetY := float64(radius) * math.Sin(math.Pi/3.0*float64(i))
		panic("todo")
		NewVertex()
	}
}
