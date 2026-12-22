package planner

import (
	"slices"
	"sort"
	"strconv"
	"strings"
)

// do turns until every train arrive
func Simulation(trains []Train) []string {

	result := []string{}
	for !AllArrived(trains) {
		result = append(result, DoOneTurn(trains))
	}
	return result
}

// this func moves every Train forward for 1 step, also checking if next station is available, and if train has arrived
func DoOneTurn(trains []Train) string {
	msg := ""
	trainOrder := TrainSort(trains) //sort the moving order
	usedTracks := map[string]bool{}

	for _, trainIdx := range trainOrder {
		t := &trains[trainIdx]

		if !t.Arrived() && t.EmptyNextStation(trains) { //not arrived and next station is available
			track := TrackKey(t.Path.Stations[t.Pos], t.Path.Stations[t.Pos+1])
			if usedTracks[track] {
				continue
			}

			t.Pos++
			usedTracks[track] = true
			msg += "T" + strconv.Itoa(t.ID) + "-" + t.Path.Stations[t.Pos] + " "
		}
	}


	return strings.TrimSpace(msg)
}

func TrackKey(from string, to string) string {
	if from < to {
		return from + "-" + to
	}
	return to + "-" + from
}

// check if the train has arrived
func (t Train) Arrived() bool {
	if t.Pos+1 == t.Path.Length {
		return true
	} else {
		return false
	}

}

// check if every train has arrived
func AllArrived(trains []Train) bool {
	for _, v := range trains {
		if v.Arrived() == false {
			return false
		}
	}
	return true
}

// sort train moving order according to the remaining distance, return a sorted list of train index (index in the trainList)
func TrainSort(trains []Train) []int {
	trainOrder := make([]int, len(trains))
	for i := range trains {
		trainOrder[i] = i
	}

	sort.Slice(trainOrder, func(i, j int) bool {
		ti := trains[trainOrder[i]]
		tj := trains[trainOrder[j]]

		remainingI := ti.Path.Length - ti.Pos
		remainingJ := tj.Path.Length - tj.Pos

		if remainingI == remainingJ {
			return ti.ID < tj.ID
		}

		return remainingI < remainingJ
	})

	return trainOrder
}

// check if next station is available
func (t Train) EmptyNextStation(trains []Train) bool {

	occupiedStation := []string{} //all occcupied stations
	for _, v := range trains {
		if !v.Arrived() && v.Pos != 0 {
			occupiedStation = append(occupiedStation, v.Path.Stations[v.Pos])
		}
	}

	if !t.Arrived() && !slices.Contains(occupiedStation, t.Path.Stations[t.Pos+1]) {
		return true
	} else {
		return false
	}
}
