package image

import (
	"testing"

	"github.com/rudraditya21/dockui/internal/types"
)

func TestFilteredImagesSearchesRepositoryTagAndID(t *testing.T) {
	images := []types.Image{
		{ID: "sha256:abc", Repository: "example/api", Tag: "latest"},
		{ID: "sha256:def", Repository: "example/web", Tag: "stable"},
	}

	got := FilteredImages(images, State{Search: SearchState{Query: "STABLE"}})
	if len(got) != 1 || got[0].ID != "sha256:def" {
		t.Fatalf("tag search returned %#v, want only sha256:def", got)
	}

	got = FilteredImages(images, State{Search: SearchState{Query: "sha256:abc"}})
	if len(got) != 1 || got[0].Repository != "example/api" {
		t.Fatalf("ID search returned %#v, want only example/api", got)
	}
}
