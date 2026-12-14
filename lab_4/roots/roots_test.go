package roots

import (
	"slices"
	"testing"
)

func TestVisitAgainstBruteForce(t *testing.T) {
	for modulus := uint64(2); modulus <= 500; modulus++ {
		var got []uint64
		err := Visit(modulus, func(root uint64) { got = append(got, root) })
		if err != nil {
			t.Fatalf("modulus %d: %v", modulus, err)
		}

		slices.Sort(got)
		want := bruteForceRoots(modulus)
		if !slices.Equal(got, want) {
			t.Fatalf("modulus %d: got %v, want %v", modulus, got, want)
		}
	}
}

func bruteForceRoots(modulus uint64) []uint64 {
	var candidates []uint64
	var maxOrder, units uint64
	for candidate := uint64(1); candidate < modulus; candidate++ {
		value := candidate
		for order := uint64(1); order < modulus; order++ {
			if value != 1 {
				value = value * candidate % modulus
				continue
			}

			units++
			if order > maxOrder {
				maxOrder = order
				candidates = nil
			}
			if order == maxOrder {
				candidates = append(candidates, candidate)
			}
			break
		}
	}
	if maxOrder != units {
		return nil
	}
	return candidates
}

func TestVisitRejectsInvalidInput(t *testing.T) {
	for _, modulus := range []uint64{0, 1} {
		err := Visit(modulus, func(uint64) { t.Fatalf("visited a root for modulus %d", modulus) })
		if err == nil {
			t.Fatalf("accepted modulus %d", modulus)
		}
	}
	if err := Visit(7, nil); err == nil {
		t.Fatal("accepted a nil visitor")
	}
}
