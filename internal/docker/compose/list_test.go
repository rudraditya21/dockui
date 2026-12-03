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
	}{
		{name: "JSON array", fixture: "compose-ls-array.json", want: []string{"api", "worker"}},
		{name: "JSON lines", fixture: "compose-ls-lines.jsonl", want: []string{"api", "worker"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("testdata", test.fixture))
			if err != nil {
				t.Fatal(err)
			}

			projects, parseErr := composeProjectsFromOutput(string(data))
			if parseErr != "" {
				t.Fatalf("composeProjectsFromOutput() error = %q", parseErr)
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
