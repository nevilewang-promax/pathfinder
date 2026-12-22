package network

import (
	"strings"
	"strconv"
	"slices"
	"fmt"
)

func parseStation(line string, stations map[string]*Station, seenCoords map[Coordinates]string) error {
	splitted := strings.Split(line, ",")
	if len(splitted) != 3 {
		return fmt.Errorf("Error: invalid station format: %q", line)
	}

	name := strings.TrimSpace(splitted[0])
	x := strings.TrimSpace(splitted[1])
	y := strings.TrimSpace(splitted[2])

	if !isValidStationName(name) {
		return fmt.Errorf("Error: invalid station name: %q", name)
	}

	// Check duplicate station name
	if _, exists := stations[name]; exists {
		return fmt.Errorf("Error: duplicate station name: %q", name)
	}

	//Any coordinates which are not a valid positive integer
	convertedX, err := strconv.Atoi(x)
	if err != nil || convertedX < 0 {
		return fmt.Errorf("Error: invalid x coordinate for station %q", name)
	}

	convertedY, err := strconv.Atoi(y)
	if err != nil || convertedY < 0 {
		return fmt.Errorf("Error: invalid y coordinate for station %q", name)
	}
	
	coords := Coordinates{
		X: uint(convertedX),
		Y: uint(convertedY),
	}

	// Check duplicate coordinates
	if existingStation, exists := seenCoords[coords]; exists {
		return fmt.Errorf("Error: duplicate coordinates detected for stations %q and %q", existingStation,	name)
	}

	seenCoords[coords] = name

	station := &Station{
		Name:        name,
		Coordinates: coords,
		Connections: []string{},
	}

	stations[name] = station

	return nil
}

func parseConnection(line string, stations map[string]*Station) error {
	splitted := strings.Split(line, "-")
	if len(splitted) != 2 {
		return fmt.Errorf("Error: invalid connection format: %q", line)	
	}

	name1, name2 := strings.TrimSpace(splitted[0]),  strings.TrimSpace(splitted[1])

	if !isValidStationName(name1) || !isValidStationName(name2)  {
		return fmt.Errorf("Error: invalid station name in connection: %q", line)
	}

	if name1 == name2 {
		return fmt.Errorf("Error: station cannot connect to itself: %q", name1)
	}			

	st1, ok1 := stations[name1]
	st2, ok2 := stations[name2]

	//Any connection with a stations which does not exist
	if !ok1 || !ok2 {
		return fmt.Errorf("Error: non-existing station in connection %q %q", name1, name2)
	}

	// Duplicate connection.
	if slices.Contains(st1.Connections, name2) ||
		slices.Contains(st2.Connections, name1) {
		return fmt.Errorf("Error: duplicate connection between %q and %q", name1, name2)
	}

	st1.Connections = append(st1.Connections, name2)
	st2.Connections = append(st2.Connections, name1)

	return nil
}

//Check Invalid station names
func isValidStationName(name string) bool{
    if name == "" {
        return false
    }	

	for _, char := range name {
		if (char < 'a' || char > 'z') && char != '_' && (char < '0' || char > '9') {
			return false
		}
	}

	return true
}