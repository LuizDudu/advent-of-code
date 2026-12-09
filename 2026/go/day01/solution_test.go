package day01

import (
	"testing"
)

const exampleInput = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestPart1(t *testing.T) {
	answer := Part1(exampleInput)
	expected := 186276

	if answer != expected {
		t.Errorf("Answer = %d; expected %d", answer, expected)
		return
	}
}

func TestPart2(t *testing.T) {
	answer := Part2(exampleInput)
	expected := 193050

	if answer != expected {
		t.Errorf("Answer = %d; expected %d", answer, expected)
		return
	}
}
