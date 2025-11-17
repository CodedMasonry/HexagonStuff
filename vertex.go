package main

type Vertex struct {
	X      int
	Y      int
	Parent *Hexagon
}

func NewVertex(x int, y int, parent *Hexagon) Vertex {
	return Vertex{
		X:      x,
		Y:      y,
		Parent: parent,
	}
}
