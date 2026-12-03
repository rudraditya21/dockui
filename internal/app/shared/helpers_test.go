package shared

import (
	"reflect"
	"testing"
)

func TestSelectionHelpersClampAtListBoundaries(t *testing.T) {
	tests := []struct {
		name     string
		selected int
		count    int
		delta    int
		want     int
	}{
		{name: "empty list", selected: 4, count: 0, delta: 1, want: 0},
		{name: "move before first item", selected: 0, count: 3, delta: -1, want: 0},
		{name: "move after last item", selected: 2, count: 3, delta: 1, want: 2},
		{name: "move within list", selected: 0, count: 3, delta: 1, want: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := MoveSelection(test.selected, test.count, test.delta); got != test.want {
				t.Fatalf("MoveSelection() = %d, want %d", got, test.want)
			}
		})
	}
}

func TestClampSelectionByKeyPreservesIdentityAcrossReordering(t *testing.T) {
	type item struct {
		id string
	}

	items := []item{{id: "second"}, {id: "first"}}
	selected, key := ClampSelectionByKey(0, "first", items, func(value item) string {
		return value.id
	})
	if selected != 1 || key != "first" {
		t.Fatalf("selection = (%d, %q), want (1, %q)", selected, key, "first")
	}

	selected, key = ClampSelectionByKey(4, "missing", items, func(value item) string {
		return value.id
	})
	if selected != 1 || key != "first" {
		t.Fatalf("missing identity fallback = (%d, %q), want (1, %q)", selected, key, "first")
	}

	selected, key = ClampSelectionByKey(0, "first", nil, func(value item) string {
		return value.id
	})
	if selected != 0 || key != "" {
		t.Fatalf("empty list selection = (%d, %q), want (0, empty)", selected, key)
	}
}

func TestMarkedItemsTogglePruneAndPreserveListOrder(t *testing.T) {
	type item struct{ name string }
	items := []item{{"first"}, {"second"}, {"third"}}

	marked := ToggleMarked(nil, "third")
	marked = ToggleMarked(marked, "first")
	if got, want := OrderedMarkedKeys(items, marked, func(value item) string { return value.name }), []string{"first", "third"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ordered marked keys = %#v, want %#v", got, want)
	}

	marked = PruneMarked(marked, items[:2], func(value item) string { return value.name })
	if got, want := OrderedMarkedKeys(items[:2], marked, func(value item) string { return value.name }), []string{"first"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("marked keys after pruning removed items = %#v, want %#v", got, want)
	}

	marked = ToggleMarked(marked, "first")
	if marked != nil {
		t.Fatalf("marked items after toggling off the last item = %#v, want nil", marked)
	}
}
