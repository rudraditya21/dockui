package compose

import "testing"

func TestComposePSRows(t *testing.T) {
	tests := []struct {
		name    string
		output  string
		want    []string
		wantErr bool
	}{
		{
			name:   "JSON array",
			output: `[{"Name":"api-1","Service":"api"},{"Name":"web-1","Service":"web"}]`,
			want:   []string{"api-1", "web-1"},
		},
		{
			name:   "JSON lines",
			output: "{\"Name\":\"api-1\",\"Service\":\"api\"}\n{\"Name\":\"web-1\",\"Service\":\"web\"}\n",
			want:   []string{"api-1", "web-1"},
		},
		{
			name:   "empty output",
			output: " \n",
			want:   []string{},
		},
		{
			name:    "malformed output",
			output:  "not JSON",
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rows, err := composePSRows(test.output)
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
		})
	}
}
