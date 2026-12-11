package day02

import "testing"

func TestPart1(t *testing.T) {
	answer1 := Part1("roygbv")
	expected1 := 11

	answer2 := Part1("vbgyor")
	expected2 := 30

	answer3 := Part1("vvvvvv")
	expected3 := 35

	if answer1 != expected1 {
		t.Errorf("TestPart1(): expected %d, actual %d", expected1, answer1)
	}

	if answer2 != expected2 {
		t.Errorf("TestPart1(): expected %d, actual %d", expected2, answer2)
	}

	if answer3 != expected3 {
		t.Errorf("TestPart1(): expected %d, actual %d", expected3, answer3)
	}
}

func TestPart2(t *testing.T) {
	answer1 := Part2("vrvbvg")
	expected1 := 33

	answer2 := Part2("groovyyoyo")
	expected2 := 55

	answer3 := Part2("roygbvroygbvroygbv")
	expected3 := 103

	if answer1 != expected1 {
		t.Errorf("TestPart1(): expected %d, actual %d", expected1, answer1)
	}

	if answer2 != expected2 {
		t.Errorf("TestPart1(): expected %d, actual %d", expected2, answer2)
	}

	if answer3 != expected3 {
		t.Errorf("TestPart1(): expected %d, actual %d", expected3, answer3)
	}
}
