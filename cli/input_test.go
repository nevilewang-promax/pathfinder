package cli

import (
	"os"
	"testing"
)

func TestIsValidInput(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		path    string
		want    *InitialInput
		wantErr bool
	}{
		//test samples
		{
			name: "valid input",
			args: []string{"program", "../path.txt", "a", "b", "3"},
			path: "../path.txt",
			want: &InitialInput{
				Path:           "../path.txt",
				StartStation:   "a",
				EndStation:     "b",
				NumberOfTrains: 3,
			},
			wantErr: false,
		},
		{
			name:    "incorrect number of arguments",
			args:    []string{"program", "../path.txt", "a", "b"},
			path:    "../path.txt",
			wantErr: true,
		},
		{
			name:    "invalid file path",
			args:    []string{"program", "wrong.txt", "a", "b"},
			path:    "../path.txt",
			wantErr: true,
		},
		{
			name:    "same station names",
			args:    []string{"program", "wrong.txt", "a", "a", "3"},
			path:    "../path.txt",
			wantErr: true,
		},
		{
			name:    "invalid number of trains",
			args:    []string{"program", "wrong.txt", "a", "a", "XXX"},
			path:    "../path.txt",
			wantErr: true,
		},
		{
			name:    "zero trains",
			args:    []string{"program", "wrong.txt", "a", "a", "0"},
			path:    "../path.txt",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Args = tt.args

			got, err := IsValidInput(tt.path)

			if (err != nil) != tt.wantErr {
				t.Fatalf("IsValidInput() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr {
				if got.Path != tt.want.Path ||
					got.StartStation != tt.want.StartStation ||
					got.EndStation != tt.want.EndStation ||
					got.NumberOfTrains != tt.want.NumberOfTrains {
					t.Errorf("IsValidInput() = %+v, want %+v", got, tt.want)
				}
			}
		})
	}
}
