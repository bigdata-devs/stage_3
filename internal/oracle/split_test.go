package oracle

import (
	"errors"
	"testing"

	"boogle-engine/internal/models"
)

func TestBalancedSplitLeavesTheClosestHalves(t *testing.T) {
	index := NewReferenceIndex()
	index.Add(models.Book{ID: 1, Body: "alpha bravo charlie"})
	index.Add(models.Book{ID: 2, Body: "alpha bravo delta"})
	index.Add(models.Book{ID: 3, Body: "alpha echo"})

	split, err := index.BalancedSplit()
	if err != nil {
		t.Fatal(err)
	}
	want := Split{Term: "bravo", Lower: 3, Upper: 5}
	if split != want {
		t.Fatalf("split = %+v, want %+v", split, want)
	}
}

func TestBalancedSplitCountsPostingsNotFrequencies(t *testing.T) {
	index := NewReferenceIndex()
	index.Add(models.Book{ID: 1, Body: "alpha alpha alpha alpha alpha bravo"})
	index.Add(models.Book{ID: 2, Body: "charlie delta"})

	split, err := index.BalancedSplit()
	if err != nil {
		t.Fatal(err)
	}
	want := Split{Term: "charlie", Lower: 2, Upper: 2}
	if split != want {
		t.Fatalf("split = %+v, want %+v", split, want)
	}
}

func TestBalancedSplitNeedsTwoTerms(t *testing.T) {
	index := NewReferenceIndex()
	index.Add(models.Book{ID: 1, Body: "alpha alpha"})

	if _, err := index.BalancedSplit(); !errors.Is(err, ErrTooFewTerms) {
		t.Fatalf("error = %v, want ErrTooFewTerms", err)
	}
}
