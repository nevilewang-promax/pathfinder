package network

type Station struct {
 Name     string
 Coordinates Coordinates
 Connections []string
}

type Coordinates struct {
	X uint
	Y uint
}

type Network struct {
	Stations map[string]*Station
}
