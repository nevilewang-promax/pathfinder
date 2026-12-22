package network

import (
	"slices"
	"testing"
)

//helper func
func NewNetwork() *Network {
	return &Network{
		Stations: map[string]*Station{
			"beethoven": {
				Name:        "beethoven",
				Coordinates: Coordinates{1, 6},
				Connections: []string{
					"handel",
					"verdi",
					"albinoni",
				},
			},
			"verdi": {
				Name:        "verdi",
				Coordinates: Coordinates{7, 1},
				Connections: []string{
					"beethoven",
					"part",
					"albinoni",
				},
			},
			"albinoni": {
				Name:        "albinoni",
				Coordinates: Coordinates{1, 1},
				Connections: []string{
					"verdi",
					"beethoven",
					"mozart",
				},
			},
			"handel": {
				Name:        "handel",
				Coordinates: Coordinates{3, 14},
				Connections: []string{
					"beethoven",
					"mozart",
				},
			},
			"mozart": {
				Name:        "mozart",
				Coordinates: Coordinates{14, 9},
				Connections: []string{
					"handel",
					"albinoni",
					"part",
				},
			},
			"part": {
				Name:        "part",
				Coordinates: Coordinates{10, 0},
				Connections: []string{
					"verdi",
					"mozart",
				},
			},
		},
	}
}

//helper func
func newSeenCoordinates() map[Coordinates]string {
	return map[Coordinates]string{
		{1, 6}:  "beethoven",
		{7, 1}:  "verdi",
		{1, 1}:  "albinoni",
		{3, 14}: "handel",
		{14, 9}: "mozart",
		{10, 0}: "part",
	}
}

func TestParseStation(t *testing.T) {
	tests := []struct {
		name            string
		line            string
		wantErr         string
		wantStation     string
		wantCoordinates Coordinates
	}{
		{
			name:            "valid station",
			line:            "beethoven_2,2,12",
			wantErr:         "",
			wantStation:     "beethoven_2",
			wantCoordinates: Coordinates{2, 12},
		},
		{
			name:            "invalid format",
			line:            "beethoven,1,6,3",
			wantErr:         `invalid station format: "beethoven,1,6,3"`,
			wantStation:     "",
			wantCoordinates: Coordinates{},
		},
		{
			name:            "invalid coordinate x",
			line:            "beethoven_3,-1,6",
			wantErr:         `invalid x coordinate for station "beethoven_3"`,
			wantStation:     "",
			wantCoordinates: Coordinates{},
		},
		{
			name:            "invalid coordinate y",
			line:            "beethoven_4,1,-6",
			wantErr:         `invalid y coordinate for station "beethoven_4"`,
			wantStation:     "",
			wantCoordinates: Coordinates{},
		},
		{
			name:            "duplicate coordinates",
			line:            "beethoven_1,1,6",
			wantErr:         `duplicate coordinates detected for stations "beethoven" and "beethoven_1"`,
			wantStation:     "",
			wantCoordinates: Coordinates{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			network := NewNetwork()
			coordinates := newSeenCoordinates()

			err := parseStation(tt.line, network.Stations, coordinates)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				//asserts if data was added
				station, ok := network.Stations[tt.wantStation]
				if !ok {
					t.Fatalf("station %q was not added", tt.wantStation)
				}

				if station.Coordinates != tt.wantCoordinates {
					t.Fatalf("got %+v, want %+v", station.Coordinates, tt.wantCoordinates)
				}

				if coordinates[tt.wantCoordinates] != tt.wantStation {
					t.Fatalf("coordinates map not updated")
				}

			} else {
				//asserts expected error
				if err == nil {
					t.Fatalf("expected error: %v, got nil", tt.wantErr)
				}
				if err.Error() != "Error: "+tt.wantErr {
					t.Fatalf("expected error: %v, got %v", tt.wantErr, err)
				}
			}
		})
	}
}

func TestParseConnection(t *testing.T) {
	tests := []struct {
		name       string
		connection string
		wantErr    string
		station1   string
		station2   string
	}{
		{
			name:       "valid connection",
			connection: "beethoven-mozart",
			wantErr:    "",
			station1:   "beethoven",
			station2:   "mozart",
		},
		{
			name:       "invalid format",
			connection: "beethoven,mozart",
			wantErr:    `invalid connection format: "beethoven,mozart"`,
		},
		{
			name:       "invald connection",
			connection: "beethoven-beethoven",
			wantErr:    `station cannot connect to itself: "beethoven"`,
		},
		{
			name:       "non existing station",
			connection: "beethoven-nonexisting",
			wantErr:    `non-existing station in connection "beethoven" "nonexisting"`,
		},
		{
			name:       "duplicate connection",
			connection: "beethoven-handel",
			wantErr:    `duplicate connection between "beethoven" and "handel"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			network := NewNetwork()

			err := parseConnection(tt.connection, network.Stations)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error %v", err)
				}
				//assert modification
				s1, ok1 := network.Stations[tt.station1]
				s2, ok2 := network.Stations[tt.station2]

				if !ok1 {
					t.Fatalf("%q station does not exist in network", tt.station1)
				}

				if !ok2 {
					t.Fatalf("%q station does not exist in network", tt.station2)
				}

				if !slices.Contains(s1.Connections, s2.Name) {
					t.Fatalf("%q missing connection %q", tt.station1, s2.Name)
				}

				if !slices.Contains(s2.Connections, s1.Name) {
					t.Fatalf("%q missing connection %q", tt.station2, s1.Name)
				}

			} else {
				//assert error
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.wantErr)
				}
				if err.Error() != "Error: "+tt.wantErr {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
			}
		})
	}
}

func TestIsValidStationName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			"valid name",
			"station_1",
			true,
		},
		{
			"empty input",
			"",
			false,
		},
		{
			"contains capital letter",
			"Station_1",
			false,
		},
		{
			"only underscores allowed",
			"station-1",
			false,
		},
		{
			"only english letters allowed",
			"станция_1",
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got := isValidStationName(tt.input)

			if got != tt.want {
				t.Errorf("isValidStationName(%s) expected %v, but got %v", tt.input, tt.want, got)
			}

		})
	}
}
