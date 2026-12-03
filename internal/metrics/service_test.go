package metrics

import "testing"

func TestFirstCPUPercent(t *testing.T) {
	tests := []struct {
		name      string
		values    []float64
		wantValue float64
		wantOK    bool
	}{
		{name: "no readings", values: nil, wantValue: 0, wantOK: false},
		{name: "one reading", values: []float64{12.5}, wantValue: 12.5, wantOK: true},
		{name: "uses aggregate reading", values: []float64{7.25, 99}, wantValue: 7.25, wantOK: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotValue, gotOK := firstCPUPercent(test.values)
			if gotValue != test.wantValue || gotOK != test.wantOK {
				t.Fatalf("firstCPUPercent(%v) = (%v, %v), want (%v, %v)", test.values, gotValue, gotOK, test.wantValue, test.wantOK)
			}
		})
	}
}
