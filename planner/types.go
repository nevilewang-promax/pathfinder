package planner

type Path struct {
	ID int //start from 1
	Stations []string
	Length int //# of stations
}

type Train struct {
	ID int //from 1
	Path Path
	Pos int //start from 0
}