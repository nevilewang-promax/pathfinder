package cli

import (
	"os"
	"errors"
	"strings"
	"strconv"
)

// Error handling :
// - Incorrect number of command line arguments
// - Wrong file path
// - Start and end station are the same
// - Number of trains is not a valid positive integer

func IsValidInput(path string) (*InitialInput, error){
	sliceOfArguments := os.Args[1:]

	if len(sliceOfArguments) != 4 {
		return nil, errors.New("Error: Incorrect number of command line arguments\nUsage: go run . [path to file containing network map] [start station] [end station] [number of trains]")
	}

	filePath, numberOfTrains := strings.TrimSpace(sliceOfArguments[0]), strings.TrimSpace(sliceOfArguments[3])
	startStation, endStation := strings.TrimSpace(sliceOfArguments[1]), strings.TrimSpace(sliceOfArguments[2])

	file, err := os.Open(filePath)
	if err != nil {
		return nil, errors.New("Error: Invalid file path provided")
	}
	defer file.Close()	

	if startStation == endStation {
		return nil, errors.New("Error: Start and end station are the same")
	}

	converted, err := strconv.Atoi(numberOfTrains)

	if err != nil || converted <= 0 {
		return nil, errors.New("Error: Number of trains is not a valid positive integer")
	}

	input := &InitialInput{
		Path : filePath, 
		StartStation : startStation, 
		EndStation : endStation, 
		NumberOfTrains: converted,
	}

	return input, nil
}