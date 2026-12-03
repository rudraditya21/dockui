package shared

import (
	"reflect"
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
