package network

import (
	"os"
	"bufio"
	"fmt"
	"strings"
)

func BuildNetworkMap(path string) (*Network, error){

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("Error: Failed to parse inputfile %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	inStations := false
	inConnections := false

	network := &Network{make(map[string]*Station)}
	seenCoords := make(map[Coordinates]string)
	var connectionLines []string

	for scanner.Scan() {
		line := removeComments(scanner.Text())

		if line == "" {
			continue
		}

		switch line {
			case "stations:":
				inStations = true
				inConnections = false
				continue
			case "connections:":
				inConnections = true
				inStations = false
				continue
		}

		if inStations {
			if err := parseStation(line, network.Stations, seenCoords); err != nil {
				return nil, err
			}		
			continue	
		}

		if inConnections {
			connectionLines = append(connectionLines, line)
			continue
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("Error: error reading file: %w", err)
	}	
	
	if len(network.Stations) == 0 {
		return nil, fmt.Errorf("Error: no stations defined")
	}
	
	if len(network.Stations) > 10000 {
		return nil, fmt.Errorf("Error: station number should be less than 10K. provided: %d", len(network.Stations))
	}	
	

	for _, line := range connectionLines {
		if err := parseConnection(line, network.Stations); err != nil {
			return nil, err
		}
	}	

	return network, nil
}

func removeComments(line string) string {
    if index := strings.Index(line, "#"); index != -1 {
        line = line[:index]
    }
    return strings.TrimSpace(line)	
}