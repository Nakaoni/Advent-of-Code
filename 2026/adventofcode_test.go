package main

import (
	"testing"
)

func assertEquals[T comparable](t testing.TB, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("want %v, got %v instead.", want, got)
	}
}

func TestDay1(t *testing.T) {
	var example1 = []int{
		57,
		57,
		55,
		57,
		76,
		78,
		57,
		45,
		43,
		78,
		43,
		76,
		43,
		78,
		57,
		45,
		57,
		76,
		43,
		43,
		76,
	}

	t.Run("Test day1 - 1", func(t *testing.T) {
		want := "186276"
		got := day1.run(example1, 1)

		assertEquals(t, got, want)
	})
	t.Run("Test day1 - 2", func(t *testing.T) {
		want := "193050"
		got := day1.run(example1, 2)

		assertEquals(t, got, want)
	})
}

func TestDay2(t *testing.T) {
	t.Run("Test day2 - 1", func(t *testing.T) {
		var instruction1 = "obbvb"
		var instruction2 = "roygbv"
		var instruction3 = "vbgyor"
		var instruction4 = "vvvvvv"

		want := "16"
		got := day2.run(instruction1, 1)
		assertEquals(t, got, want)

		want = "11"
		got = day2.run(instruction2, 1)
		assertEquals(t, got, want)

		want = "30"
		got = day2.run(instruction3, 1)
		assertEquals(t, got, want)

		want = "35"
		got = day2.run(instruction4, 1)
		assertEquals(t, got, want)
	})
	t.Run("Test day2 - 2", func(t *testing.T) {
		var instruction = "rybryb"
		want := "rrbbyy"
		newInstruction := day2.arrange(instruction, len(instruction), 'r', nil, 0)
		assertEquals(t, newInstruction, want)
		want = "32"
		got := day2.run(newInstruction, 2)
		assertEquals(t, got, want)

		instruction = "vrvbvg"
		want = "rvvvbg"
		newInstruction = day2.arrange(instruction, len(instruction), 'r', nil, 0)
		assertEquals(t, newInstruction, want)
		want = "33"
		got = day2.run(newInstruction, 2)
		assertEquals(t, got, want)

		instruction = "groovyyoyo"
		newInstruction = day2.arrange(instruction, len(instruction), 'r', nil, 0)
		want = "55"
		got = day2.run(newInstruction, 2)
		assertEquals(t, got, want)

		instruction = "roygbvroygbvroygbv"
		newInstruction = day2.arrange(instruction, len(instruction), 'r', nil, 0)
		want = "103"
		got = day2.run(newInstruction, 2)
		assertEquals(t, got, want)
	})
}
