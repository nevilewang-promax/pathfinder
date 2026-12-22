package planner

import (
	"gitea.kood.tech/amankeldikurban/pathfinder/network"
)

func FindKShortestPaths(network *network.Network, start, target string, k int) ([]Path, bool) {
	stations := network.Stations
	type state struct {
		node string
		path []string
	}

	queue := []state{{node: start, path: []string{start}}}
	var results []Path
	
	bestDepth := make(map[string]int)

	for len(queue) > 0 && len(results) < k {
		current := queue[0]
		queue = queue[1:]
		depth := len(current.path)

		if bd, ok := bestDepth[current.node]; ok {
			if depth > bd+2 {
				continue
			}
		}

		bestDepth[current.node] = depth

		if current.node == target {
			results = append(results, Path{
				Stations: append([]string{}, current.path...),
				Length:   len(current.path),
			})
			continue
		}

		for _, neighbor := range stations[current.node].Connections {
			if contains(current.path, neighbor) {
				continue
			}

			newPath := append([]string{}, current.path...)
			newPath = append(newPath, neighbor)

			queue = append(queue, state{
				node: neighbor,
				path: newPath,
			})
		}
	}

	if len(results) == 0 {
		return results, false
	}

	return results, true
}

func contains(path []string, node string) bool {

	for _, p := range path {
		if p == node {
			return true
		}
	}

	return false
}