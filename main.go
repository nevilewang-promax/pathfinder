package main

import (
	"fmt"
	"os"
	"gitea.kood.tech/amankeldikurban/pathfinder/cli"
	"gitea.kood.tech/amankeldikurban/pathfinder/network"
	"gitea.kood.tech/amankeldikurban/pathfinder/planner"
)

func main() {
	const FILEPATH = "path.txt"
	input, err := cli.IsValidInput(FILEPATH)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	networkMap, err := network.BuildNetworkMap(input.Path)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	validStations, err := network.IsValidStation(networkMap, input.StartStation, input.EndStation)

	if !validStations {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	bestTurns, bestAllocation, result, bestPaths, found := planner.OptimizeRoutes(networkMap, input.StartStation, input.EndStation, input.NumberOfTrains)

	if !found {
		fmt.Printf("No paths found between the %q and %q stations:", input.StartStation, input.EndStation)
		return
	}

	fmt.Println("Best total turns:", bestTurns)
	fmt.Println()
	fmt.Println("Best allocation:", bestAllocation)
	fmt.Println()
	fmt.Println("Best paths:", bestPaths)
	fmt.Println()

	// Print movement turns after simulation returns them, keeping planner
	// functions reusable for tests or optimizer comparisons.
	for _, line := range result {
		fmt.Println(line)
	}
	// -----------------------------------------------------------------------------
}
