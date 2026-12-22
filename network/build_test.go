package network

import (
	"testing"
)

//helper
func generateInput() string {
	input := `
		stations:
		beethoven,1,6
		verdi,7,1
		albinoni,1,1
		handel,3,14
		mozart,14,9
		part,10,0

		connections:
		beethoven-handel
		handel-mozart
		beethoven-verdi
		verdi-part
		verdi-albinoni
		beethoven-albinoni
		albinoni-mozart
		mozart-part	
	`

	return input
}

func TestBuildNetworkMap(t *testing.T) {
	tests := []struct {
		name string
		path string
		want *Network
		wantErr string
	} {
		{
			"valid input", 
			"path.txt",
			NewNetwork(), 
			"",
		},
		{
			"invalid input", 
			"mock path.txt",
			nil, 
			"Failed to parse inputfile open mock path.txt: no such file or directory",
		},	
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got, err := BuildNetworkMap(tt.path)

			if err == nil {
				if got != tt.want {
					t.Errorf("expected %v, got %v", tt.want, got)
				}
			} else {
				if err == nil {
					t.Fatalf("expected error: %v, got nil", err)
				}
			}
		})
	}
	
}

func TestRemoveComments(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{
			name: "remove trailing comment",
			line: "st_pancras,5,15 # international",
			want: "st_pancras,5,15",
		},
		{
			name: "remove full line comment",
			line: "# st_pancras,5,15 # international",
			want: "",
		},
		{
			name: "remove everything after first comment",
			line: "st_pancras,5,15 # international # international2",
			want: "st_pancras,5,15",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := removeComments(tt.line)

			if got != tt.want {
				t.Errorf("wanted %s, got %s", tt.want, got)
			}
		})
	}
}