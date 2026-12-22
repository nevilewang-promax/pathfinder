package network

import (
	"fmt"
)

// Error handling :
// - Start station does not exist
// - End station does not exist

func IsValidStation(network *Network, startStation, endStation string) (bool, error) {

	stations := network.Stations

	_, ok1 := stations[startStation]
	_, ok2 := stations[endStation]

	if !ok1 {
		return false, fmt.Errorf("Error: Start station - %s does not exist\n", startStation)
	}

	if !ok2 {
		return false, fmt.Errorf("Error: End station - %s does not exist\n", endStation)
	}	


	return true, nil
}