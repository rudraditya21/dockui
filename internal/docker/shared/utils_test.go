package shared

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDecodeJSONLinesFromOutput(t *testing.T) {
	tests := []struct {
		name    string
		output  string
		want    []map[string]string
		wantErr bool
	}{
		{
			name:   "empty output",
			output: " \n",
			want:   []map[string]string{},
		},
		{
			name:   "multiple JSON lines and blank lines",
			output: "{\"name\":\"first\"}\n\n {\"name\":\"second\"} \n",
			want: []map[string]string{
				{"name": "first"},
				{"name": "second"},
			},
		},
		{
			name:    "malformed JSON",
			output:  "{invalid}",
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := DecodeJSONLinesFromOutput[map[string]string](test.output)
			if (err != "") != test.wantErr {
				t.Fatalf("error = %q, want error = %v", err, test.wantErr)
			}
			if !test.wantErr && !reflect.DeepEqual(got, test.want) {
				t.Fatalf("decoded output = %#v, want %#v", got, test.want)
			}
		})
	}
}

func TestDecodeJSONArrayOrLinesFromOutput(t *testing.T) {
	tests := []struct {
		name    string
		output  string
		want    []map[string]string
		wantErr bool
	}{
		{
			name:   "JSON array",
			output: `[{"name":"first"},{"name":"second"}]`,
			want: []map[string]string{
				{"name": "first"},
				{"name": "second"},
			},
		},
		{
			name:   "JSON lines",
			output: "{\"name\":\"first\"}\n{\"name\":\"second\"}",
			want: []map[string]string{
				{"name": "first"},
				{"name": "second"},
			},
		},
		{
			name: "empty output",
			want: []map[string]string{},
		},
		{
			name:    "malformed output",
			output:  "not JSON",
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := DecodeJSONArrayOrLinesFromOutput[map[string]string](test.output)
			if (err != "") != test.wantErr {
				t.Fatalf("error = %q, want error = %v", err, test.wantErr)
			}
			if !test.wantErr && !reflect.DeepEqual(got, test.want) {
				t.Fatalf("decoded output = %#v, want %#v", got, test.want)
			}
		})
	}
}

func TestDecodeDockerPSFixture(t *testing.T) {
	type containerRow struct {
		ID     string `json:"ID"`
		Names  string `json:"Names"`
		Image  string `json:"Image"`
		Ports  string `json:"Ports"`
		State  string `json:"State"`
		Status string `json:"Status"`
	}

	data, err := os.ReadFile(filepath.Join("testdata", "docker-ps-lines.jsonl"))
	if err != nil {
		t.Fatal(err)
	}

	rows, parseErr := DecodeJSONLinesFromOutput[containerRow](string(data))
	if parseErr != "" {
		t.Fatalf("DecodeJSONLinesFromOutput() error = %q", parseErr)
	}
	if len(rows) != 2 || rows[0].ID != "abc123" || rows[1].Ports != "8080/tcp" {
		t.Fatalf("decoded rows = %#v", rows)
	}
	if rows[0].Ports != "" {
		t.Errorf("omitted Ports = %q, want empty", rows[0].Ports)
	}
}

func TestFormatCreatedAt(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "", want: "-"},
		{input: "2025-03-04T05:06:07Z", want: "2025-03-04 05:06"},
		{input: "2025-03-04T05:06:07.123456789Z", want: "2025-03-04 05:06"},
		{input: "not-a-date-at-all", want: "not-a-date-at-al"},
		{input: "short", want: "short"},
	}

	for _, test := range tests {
		if got := FormatCreatedAt(test.input); got != test.want {
			t.Errorf("FormatCreatedAt(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestSortedLabelPairs(t *testing.T) {
	if got := SortedLabelPairs(nil); got != nil {
		t.Fatalf("empty labels = %#v, want nil", got)
	}

	got := SortedLabelPairs(map[string]string{"z": "last", "a": "first"})
	want := []string{"a=first", "z=last"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("label pairs = %#v, want %#v", got, want)
	}
}

func TestRunDockerWithDirUsesReplaceableCommandRunner(t *testing.T) {
	originalRunner := runDockerCommand
	t.Cleanup(func() { runDockerCommand = originalRunner })

	var gotDir string
	var gotArgs []string
	runDockerCommand = func(dir string, args ...string) (string, string, error) {
		gotDir = dir
		gotArgs = append([]string(nil), args...)
		return "stdout", "stderr", nil
	}

	stdout, stderr, err := RunDockerWithDir(" /tmp/project ", "compose", "ps", "--format", "json")
	if err != nil {
		t.Fatalf("RunDockerWithDir() error = %v", err)
	}
	if stdout != "stdout" || stderr != "stderr" {
		t.Fatalf("RunDockerWithDir() = (%q, %q), want (%q, %q)", stdout, stderr, "stdout", "stderr")
	}
	if gotDir != "/tmp/project" {
		t.Errorf("runner directory = %q, want %q", gotDir, "/tmp/project")
	}
	wantArgs := []string{"compose", "ps", "--format", "json"}
	if !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Errorf("runner args = %#v, want %#v", gotArgs, wantArgs)
	}
}

func TestRunContainerMutationHandlesSuccessAndFailure(t *testing.T) {
	originalRunner := runDockerCommand
	t.Cleanup(func() { runDockerCommand = originalRunner })

	var gotArgs []string
	runDockerCommand = func(_ string, args ...string) (string, string, error) {
		gotArgs = append([]string(nil), args...)
		return "  removed api\n", "", nil
	}
	output, err := RunContainerMutation("rm", "-f", "api")
	if err != "" || output != "removed api" {
		t.Fatalf("successful mutation = (%q, %q), want (%q, empty)", output, err, "removed api")
	}
	if want := []string{"rm", "-f", "api"}; !reflect.DeepEqual(gotArgs, want) {
		t.Fatalf("mutation args = %#v, want %#v", gotArgs, want)
	}

	runDockerCommand = func(_ string, _ ...string) (string, string, error) {
		return " \n", "", nil
	}
	output, err = RunContainerMutation("rm", "-f", "api")
	if err != "" || output != "completed" {
		t.Fatalf("empty successful mutation = (%q, %q), want (%q, empty)", output, err, "completed")
	}

	runDockerCommand = func(_ string, _ ...string) (string, string, error) {
		return "", "permission denied", errors.New("exit status 1")
	}
	output, err = RunContainerMutation("rm", "-f", "api")
	if output != "" || err != "docker container: permission denied" {
		t.Fatalf("failed mutation = (%q, %q), want (empty, %q)", output, err, "docker container: permission denied")
	}
}

func TestFormatCommandErrorAddsCategoryWithoutArguments(t *testing.T) {
	got := FormatCommandError(
		CommandCategory("image", "tag", "private/repository", "secret-value"),
		"permission denied",
		errors.New("exit status 1"),
	)
	if got != "docker image: permission denied" {
		t.Fatalf("formatted error = %q, want %q", got, "docker image: permission denied")
	}
	if strings.Contains(got, "private/repository") || strings.Contains(got, "secret-value") {
		t.Fatalf("formatted error exposed command arguments: %q", got)
	}
}

func TestFormatCommandErrorUsesFallbackDetails(t *testing.T) {
	if got := FormatCommandError("docker compose", "", errors.New("exit status 1")); got != "docker compose: exit status 1" {
		t.Errorf("formatted process error = %q", got)
	}
	if got := FormatCommandError("docker compose", "", nil); got != "docker compose: no error details available" {
		t.Errorf("formatted empty error = %q", got)
	}
	missingCLI := &exec.Error{Name: "docker", Err: exec.ErrNotFound}
	if got := FormatCommandError("docker system", "", missingCLI); got != "docker system: Docker CLI not found in PATH" {
		t.Errorf("formatted missing CLI error = %q", got)
	}
}

func TestLimitedBufferCapsLongOutputAndSignalsTruncation(t *testing.T) {
	var output limitedBuffer
	output.limit = 8

	written, err := output.Write([]byte("0123456789abcdef"))
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if written != len("0123456789abcdef") {
		t.Fatalf("Write() = %d, want full input length %d", written, len("0123456789abcdef"))
	}
	if got := output.String(); got != "01234567" {
		t.Fatalf("captured output = %q, want %q", got, "01234567")
	}
	if !output.truncated {
		t.Fatal("long output was not marked as truncated")
	}
	if got := MarkOutputTruncated(output.String(), output.limit); got != "01234567\n[output truncated at 8 bytes]" {
		t.Fatalf("marked output = %q", got)
	}
}

func TestCommandOutputLimitIsReportedWithCategory(t *testing.T) {
	err := &OutputLimitError{StdoutTruncated: true, StdoutLimit: maxCommandOutputBytes}
	got := FormatCommandError("docker logs", "", err)
	want := "docker logs: Docker command output exceeded capture limit (stdout at 8 MiB truncated)"
	if got != want {
		t.Fatalf("formatted output limit = %q, want %q", got, want)
	}
}
