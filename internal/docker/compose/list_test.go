package compose

import (
	"os"
	"path/filepath"
	"testing"
)

func TestComposeProjectsFromOutput(t *testing.T) {
	tests := []struct {
		name    string
		fixture string
		want    []string
		wantErr bool
	}{
		{name: "JSON array", fixture: "compose-ls-array.json", want: []string{"api", "worker"}},
		{name: "JSON lines", fixture: "compose-ls-lines.jsonl", want: []string{"api", "worker"}},
		{name: "malformed output", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			output := "not JSON"
			if test.fixture != "" {
				data, err := os.ReadFile(filepath.Join("testdata", test.fixture))
				if err != nil {
					t.Fatal(err)
				}
				output = string(data)
			}

			projects, parseErr := composeProjectsFromOutput(output)
			if (parseErr != "") != test.wantErr {
				t.Fatalf("error = %q, want error = %v", parseErr, test.wantErr)
			}
			if test.wantErr {
				return
			}
			if len(projects) != len(test.want) {
				t.Fatalf("project count = %d, want %d", len(projects), len(test.want))
			}
			for i, project := range projects {
				if project.Name != test.want[i] {
					t.Errorf("project %d name = %q, want %q", i, project.Name, test.want[i])
				}
			}
			if projects[1].ConfigFiles != "" {
				t.Errorf("omitted ConfigFiles = %q, want empty", projects[1].ConfigFiles)
			}
		})
	}
}
