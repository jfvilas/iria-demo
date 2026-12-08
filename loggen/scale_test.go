package main

import (
	"math/rand"
	"regexp"
	"strings"
	"testing"
)

// What a Drain-style template miner does with a line before grouping it: the time, addresses and hex runs with a
// digit become <*>, then plain numbers, then any token still carrying a digit. The usual masks; a miner with
// fewer of them would see more templates, never fewer.
var (
	minerTime    = regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z`)
	minerAddress = regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}(?::\d+)?\b`)
	minerHexRun  = regexp.MustCompile(`\b[0-9a-fA-F]{8,}\b`)
	minerNumber  = regexp.MustCompile(`\b\d+(?:\.\d+)?\b`)
	minerDigit   = regexp.MustCompile(`\d`)
	minerLetter  = regexp.MustCompile(`[a-fA-F]`)
)

const minerWildcard = "<*>"

func minerTokens(line string) []string {
	masked := minerTime.ReplaceAllLiteralString(line, minerWildcard)
	masked = minerAddress.ReplaceAllLiteralString(masked, minerWildcard)
	masked = minerHexRun.ReplaceAllStringFunc(masked, func(run string) string {
		if minerDigit.MatchString(run) && minerLetter.MatchString(run) {
			return minerWildcard
		}
		return run
	})
	masked = minerNumber.ReplaceAllLiteralString(masked, minerWildcard)
	tokens := strings.Fields(masked)
	for i, t := range tokens {
		if minerDigit.MatchString(t) {
			tokens[i] = minerWildcard
		}
	}
	return tokens
}

// a line as loggen writes it (logLine), with a fixed time
func scaleLogged(n int, message string) string {
	return "2026-12-08T18:50:30.225Z " + scaleLevel(n) + " " + message
}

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

// v6: a message like a real log, 20 to 25 words and 100 to 200 characters, whatever its values say
func TestScaleMessagesLookReal(t *testing.T) {
	for n := 0; n < scaleMaxMessages; n++ {
		shortest := scaleLineWith(n, func(v scaleValue) string { return v.shortest })
		longest := scaleLineWith(n, func(v scaleValue) string { return v.longest })
		if words := len(strings.Fields(shortest)); words < 20 || words > 25 {
			t.Fatalf("message %d has %d words", n, words)
		}
		if len(shortest) < 100 || len(longest) > 200 {
			t.Fatalf("message %d is %d to %d characters: %q", n, len(shortest), len(longest), longest)
		}
		v := scaleValuesOf(n)
		if v[0].key == v[1].key {
			t.Fatalf("message %d has %s twice", n, v[0].key)
		}
	}
}

// v7: the values stay within their ends, and a message is ONE template whatever its values say
func TestScaleValuesNeverChangeTheTemplate(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for _, v := range scaleValues {
		for k := 0; k < 20000; k++ {
			got := v.render(rng)
			if len(got) < len(v.shortest) || len(got) > len(v.longest) {
				t.Fatalf("%s=%s is outside %s…%s", v.key, got, v.shortest, v.longest)
			}
		}
	}
	for n := 0; n < scaleMaxMessages; n++ {
		want := strings.Join(minerTokens(scaleLogged(n, scaleLineWith(n, func(v scaleValue) string { return v.shortest }))), " ")
		ends := []string{
			scaleLineWith(n, func(v scaleValue) string { return v.longest }),
			scaleLine(n, rng), scaleLine(n, rng), scaleLine(n, rng),
		}
		for _, line := range ends {
			if got := strings.Join(minerTokens(scaleLogged(n, line)), " "); got != want {
				t.Fatalf("message %d: %q is another template than %q", n, got, want)
			}
		}
	}
}

// No two messages merge: of the same length, they share under half of their tokens (wildcards do not count as
// equal: a template that is <*> there matches anything), and they differ in more than one place.
func TestScaleMessagesAreDistinctForAMiner(t *testing.T) {
	byLength := map[int][][]string{}
	for n := 0; n < scaleMaxMessages; n++ {
		tokens := minerTokens(scaleLogged(n, scaleLineWith(n, func(v scaleValue) string { return v.shortest })))
		byLength[len(tokens)] = append(byLength[len(tokens)], tokens)
	}
	for length, group := range byLength {
		for i := 0; i < len(group); i++ {
			for k := i + 1; k < len(group); k++ {
				same, differ := 0, 0
				for p := 0; p < length; p++ {
					switch {
					case group[i][p] == minerWildcard || group[k][p] == minerWildcard:
					case group[i][p] == group[k][p]:
						same++
					default:
						differ++
					}
				}
				if 2*same >= length || differ < 2 {
					t.Fatalf("length %d: %q and %q share %d tokens", length, strings.Join(group[i], " "), strings.Join(group[k], " "), same)
				}
			}
		}
	}
}

// v7: Zipf, and the canary's two differences keep every other message's share
func TestScaleWeights(t *testing.T) {
	a := scaleWeights(1000, false, false)
	b := scaleWeights(1000, true, true)
	sum := func(w []float64) float64 {
		s := 0.0
		for _, x := range w {
			s += x
		}
		return s
	}
	if a[0] != 1 || a[9] != 0.1 || b[0] != 0 || b[1] != 1.5 {
		t.Fatalf("weights %v %v", a[:10], b[:2])
	}
	if d := sum(a) - sum(b); d > 1e-9 || d < -1e-9 {
		t.Fatalf("B weighs %f, A %f: the other messages' shares would change", sum(b), sum(a))
	}
	top := 0.0
	for _, x := range a[:10] {
		top += x
	}
	if share := top / sum(a); share < 0.35 || share > 0.45 {
		t.Fatalf("the first ten are %.0f %% of the log", share*100)
	}
}

func TestScaleLevels(t *testing.T) {
	for n := 0; n < 100; n++ {
		if scaleLevel(n) == "ERROR" {
			t.Fatalf("message %d is an ERROR", n)
		}
	}
	if scaleLevel(0) != "INFO" || scaleLevel(1) != "DEBUG" {
		t.Fatalf("the two most said messages are %s and %s", scaleLevel(0), scaleLevel(1))
	}
}
