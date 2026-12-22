package planner

import "gitea.kood.tech/amankeldikurban/pathfinder/network"

func OptimizeRoutes(networkMap *network.Network, start string, end string, numberOfTrains int) (int, map[int]int, []string, []Path, bool) {
	//maximium k is 10
	var candidates []Path
	var found bool
	if numberOfTrains<=10 {
		candidates, found = FindKShortestPaths(networkMap, start, end, numberOfTrains)
	} else {
		candidates, found = FindKShortestPaths(networkMap, start, end, 10)
	}
	
	if !found {
		return 0, nil, nil, nil, false
	}


	bestAllocation := map[int]int{}
	bestResult := []string{}
	bestPaths := []Path{}
	bestTurns := -1

	// Try every non-empty subset deterministically instead of shuffling path order,
	// so the same input always produces the same optimized result.
	subsets := PathSubsets(candidates)


	for _, subset := range subsets {
		trainList := Allocation(copyPaths(subset), numberOfTrains)
		allocation := AllocationSummary(trainList)
		result, completed := SimulationWithLimit(trainList, 1000)
		turns := len(result)
		if !completed {
			turns = 1000
		}

		if bestTurns == -1 || turns < bestTurns {
			bestTurns = turns
			bestAllocation = allocation
			bestResult = result
			bestPaths = copyPaths(subset)
		}
	}


	return bestTurns, bestAllocation, bestResult, bestPaths, true
}

func SimulationWithLimit(trains []Train, maxTurns int) ([]string, bool) {
	// Optimizer evaluates many path subsets, so protect each simulation from deadlocks or very long runs
	result := []string{}
	for !AllArrived(trains) {
		if len(result) >= maxTurns {
			return result, false
		}

		line := DoOneTurn(trains)
		if line == "" {
			return result, false
		}

		result = append(result, line)
	}


	return result, true
}

func AllocationSummary(trains []Train) map[int]int {
	// Summarize the chosen train list back into a path->count map so the final
	// output can show the winning allocation 
	summary := make(map[int]int)
	for _, train := range trains {
		summary[train.Path.ID]++
	}


	return summary
}

func PathSubsets(paths []Path) [][]Path {
	subsets := [][]Path{}
	current := []Path{}

	var build func(int)
	build = func(index int) {
		if index == len(paths) {
			if len(current) > 0 {
				subsets = append(subsets, copyPaths(current))
			}
			return
		}

		build(index + 1)

		current = append(current, paths[index])
		build(index + 1)
		current = current[:len(current)-1]
	}

	build(0)
	return subsets
}

func copyPaths(paths []Path) []Path {
	copied := make([]Path, len(paths))
	for i, path := range paths {
		copied[i] = Path{
			ID:       path.ID,
			Stations: append([]string{}, path.Stations...),
			Length:   path.Length,
		}
	}
	return copied
}
