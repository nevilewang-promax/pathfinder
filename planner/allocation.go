// greedy algrithom + weighted bottleneck pen
package planner

import (
	"sort"
	"strings"
)

//score = path.Length + assignedCount + weightedBottleneckPenalty

// return a map with edgeUsage for the whole network
func BottleNeckFinder(shortestPaths []Path) map[string]int {
	edgeUsageMap := make(map[string]int)
	edge := ""
	for _, p := range shortestPaths {
		for statIdx := 0; statIdx < len(p.Stations)-1; statIdx++ {
			edge = p.Stations[statIdx] + "-" + p.Stations[statIdx+1]
			_, exist := edgeUsageMap[edge]
			if exist {
				edgeUsageMap[edge] += 1
			} else {
				edgeUsageMap[edge] = 1
			}
		}
	}
	return edgeUsageMap
}

// find all edges and weight in a path
func (p Path) EdgeFinder() map[string]float64 {
	edgesWeightMap := make(map[string]float64)
	edge := ""
	for statIdx := 0; statIdx < p.Length-1; statIdx++ {
		edge = p.Stations[statIdx] + "-" + p.Stations[statIdx+1]
		edgesWeightMap[edge] = (float64(p.Length) - float64(statIdx)) / float64(p.Length)
	}
	return edgesWeightMap

}

// calculate the bottleneck pen for a path
func (p Path) BottleNeckPenalty(shortestPaths []Path) float64 {
	edgesWeightMap := p.EdgeFinder()
	var penalty float64
	edgeUsageMap := BottleNeckFinder(shortestPaths)
	var usage int

	for edge, w := range edgesWeightMap {
		usage = edgeUsageMap[edge]
		penalty += float64(usage-1) * w
	}
	return penalty
}

// calculate the score for greedy algrithim
func (p Path) PathScore(assignCountMap map[int]int, shortestPaths []Path) float64 {
	return float64(p.Length) + float64(assignCountMap[p.ID]) + p.BottleNeckPenalty(shortestPaths)
}

func Allocation(shortestPaths []Path, numberOfTrains int) []Train {
	// Keep path order deterministic before assigning path IDs, because greedy
	// allocation uses this order to break ties
	sort.Slice(shortestPaths, func(i, j int) bool {
		if shortestPaths[i].Length != shortestPaths[j].Length {
			return shortestPaths[i].Length < shortestPaths[j].Length
		}
		return strings.Join(shortestPaths[i].Stations, "-") < strings.Join(shortestPaths[j].Stations, "-")
	})
	

	totalTrains := numberOfTrains
	for i := 1; i <= len(shortestPaths); i++ {
		shortestPaths[i-1].ID = i
	}

	assignCountMap := make(map[int]int)
	scoreMap := make(map[int]float64)

	for numberOfTrains > 0 {

		for _, p := range shortestPaths {
			scoreMap[p.ID] = p.PathScore(assignCountMap, shortestPaths)
		}

		//find the lowest score path
		var lowestScore float64 = 1000.0
		var lowestPathID int
		for _, p := range shortestPaths {
			id := p.ID
			score := scoreMap[id]
			if score < lowestScore {
				lowestScore = score
				lowestPathID = id
			} else if score == lowestScore {
				if assignCountMap[id] < assignCountMap[lowestPathID] {
					lowestPathID = id
				} else if assignCountMap[id] == assignCountMap[lowestPathID] && id < lowestPathID {
					lowestPathID = id
				}
			}
		}
		_, exist := assignCountMap[lowestPathID]
		if exist {
			assignCountMap[lowestPathID] += 1
		} else {
			assignCountMap[lowestPathID] = 1
		}
		numberOfTrains--
	}
	// Build trains by walking shortestPaths instead of assignCountMap, because
	// map iteration order is random in Go and would make train IDs unstable.
	trainList := make([]Train, 0, totalTrains)
	looptime := 1 //for train id
	for _, p := range shortestPaths {
		count := assignCountMap[p.ID]
		for count > 0 {
			trainList = append(trainList, Train{
				Path: p,
				Pos:  0,
				ID:   looptime,
			})
			count--
			looptime++
		}
	}
	// -----------------------------------------------------------------------------

	return trainList
}

func FindPathByID(id int, paths []Path) Path {
	for _, p := range paths {
		if p.ID == id {
			return p
		}
	}
	return Path{}
}