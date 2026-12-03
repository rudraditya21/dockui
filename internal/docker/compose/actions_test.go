package compose

import (
	"os"
	"path/filepath"
	"testing"
)

func TestComposePSRows(t *testing.T) {
	tests := []struct {
		name     string
		fixture  string
		want     []string
		wantErr  bool
		optional bool
	}{
		{
			name:     "JSON array",
			fixture:  "compose-ps-array.json",
			want:     []string{"api-1", "worker-1"},
			optional: true,
		},
		{
			name:     "JSON lines",
			fixture:  "compose-ps-lines.jsonl",
			want:     []string{"api-1", "worker-1"},
			optional: true,
		},
		{
			name:    "empty output",
			fixture: "",
			want:    []string{},
		},
		{
			name:    "malformed output",
			fixture: "",
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			output := " \n"
			if test.fixture != "" {
				data, readErr := os.ReadFile(filepath.Join("testdata", test.fixture))
				if readErr != nil {
					t.Fatal(readErr)
				}
				output = string(data)
			} else if test.wantErr {
				output = "not JSON"
			}
			rows, err := composePSRows(output)
			if (err != "") != test.wantErr {
				t.Fatalf("error = %q, want error = %v", err, test.wantErr)
			}
			if test.wantErr {
				return
			}
			if len(rows) != len(test.want) {
				t.Fatalf("row count = %d, want %d", len(rows), len(test.want))
			}
			for i, row := range rows {
				if row.Name != test.want[i] {
					t.Errorf("row %d name = %q, want %q", i, row.Name, test.want[i])
				}
			}
			if test.optional && (rows[1].Health != "" || len(rows[1].Publishers) != 0) {
				t.Errorf("optional fields were not left empty: %#v", rows[1])
			}
		})
	}
}
