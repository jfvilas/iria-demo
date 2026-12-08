package main

import (
	"strings"
	"testing"
)

func TestScaleWordListsHaveNoDigitsNorRepeats(t *testing.T) {
	for p, list := range scaleWords {
		seen := map[string]bool{}
		for _, w := range list {
			if w == "" || strings.ContainsAny(w, "0123456789 ") {
				t.Fatalf("position %d: bad word %q", p, w)
			}
			if seen[w] {
				t.Fatalf("position %d: %q twice", p, w)
			}
			seen[w] = true
		}
	}
}

func TestScaleMessagesAreDistinctForAMiner(t *testing.T) {
	byLength := map[int][][]string{}
	texts := map[string]bool{}
	for n := 0; n < scaleMaxMessages; n++ {
		w := scaleWordsOf(n)
		text := scaleText(n)
		if texts[text] {
			t.Fatalf("message %d repeats %q", n, text)
		}
		texts[text] = true
		byLength[len(w)] = append(byLength[len(w)], w)
	}
	for length, group := range byLength {
		for i := 0; i < len(group); i++ {
			for k := i + 1; k < len(group); k++ {
				same := 0
				for p := 0; p < length; p++ {
					if group[i][p] == group[k][p] {
						same++
					}
				}
				// at most one word in common in the same place: under half of the constants, level included,
				// and never a difference in a single place
				if same > 1 {
					t.Fatalf("length %d: %q and %q share %d words", length, strings.Join(group[i], " "), strings.Join(group[k], " "), same)
				}
			}
		}
	}
}

func TestScaleLevelsNeverError(t *testing.T) {
	for n := 0; n < 100; n++ {
		if scaleLevel(n) == "ERROR" {
			t.Fatalf("message %d is an ERROR", n)
		}
	}
}
