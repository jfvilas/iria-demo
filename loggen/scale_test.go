package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestScaleWordListsHaveNoDigitsNorRepeats(t *testing.T) {
	for p, slot := range append(append([]scaleSlot{}, scaleSentence...), scaleFields...) {
		if slot.words == nil {
			continue
		}
		seen := map[string]bool{}
		for _, w := range slot.words {
			if w == "" || strings.ContainsAny(w, "0123456789 =") {
				t.Fatalf("place %d: bad word %q", p, w)
			}
			if seen[w] {
				t.Fatalf("place %d: %q twice", p, w)
			}
			seen[w] = true
		}
	}
}

// v6: a message like a real log, 20 to 25 words and 100 to 200 characters with its number (#0 to #999999)
func TestScaleMessagesLookReal(t *testing.T) {
	for n := 0; n < scaleMaxMessages; n++ {
		words := scaleWordsOf(n)
		if len(words) < 20 || len(words) > 25 {
			t.Fatalf("message %d has %d words", n, len(words))
		}
		shortest := len(fmt.Sprintf("%s #%d", scaleText(n), 0))
		longest := len(fmt.Sprintf("%s #%d", scaleText(n), 999999))
		if shortest < 100 || longest > 200 {
			t.Fatalf("message %d is %d to %d characters: %q", n, shortest, longest, scaleText(n))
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
				/*
					What a miner sees: the time (a wildcard), the level, the words and the number (a wildcard).
					Montag merges at half of the tokens equal, the level counted as equal; and never a difference
					in a single place.
				*/
				tokens := length + 3
				if 2*(same+1) >= tokens || length-same < 2 {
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
