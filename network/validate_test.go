package network

import (
	"testing"
)

func TestIsValidStation(t *testing.T) {
	network := &Network{
		Stations : map[string]*Station {
			"station_1" : &Station{
				"station_1", 
				Coordinates{1,1}, 
				[]string{"station_2", "station_3"},
			},
			"station_3" : &Station{
				"station_3", 
				Coordinates{3,3}, 
				[]string{},
			},					
		},
	}
	tests := []struct {
		name string
		startStation string
		endStation string
		want bool
		wantErr bool
	} {
		{
			name : "correct", 
			startStation : "station_1",
			endStation : "station_3",
			want : true, 
			wantErr : false,
		},
		{
			name : "start station does not exist", 
			startStation : "station_4",
			endStation : "station_3",
			want : false, 
			wantErr : true,
		},		
		{
			name : "end station does not exist", 
			startStation : "station_1",
			endStation : "station_4",
			want : false, 
			wantErr : true,
		},			
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got, err := IsValidStation(network, tt.startStation, tt.endStation)

			if (err != nil) != tt.wantErr {
				t.Fatalf("IsValidStation() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("IsValidStation() = %+v, want %+v", got, tt.want)
			}
		})
	}
}