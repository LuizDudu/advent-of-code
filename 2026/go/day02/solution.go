package day02

import (
	_ "embed"
	"strings"
)

//go:embed input.txt
var Input string

const waypoints string = "roygbv"

func Part1(input string) int {
	return calculateTravel(input)
}

func Part2(input string) int {
	countedWaypoints := map[string]int{
		"r": 0,
		"g": 0,
		"b": 0,
		"v": 0,
		"y": 0,
		"o": 0,
	}

	for _, waypoint := range input {
		countedWaypoints[string(waypoint)]++
	}

	var instructions string
	waypointsOrder := []string{"r", "v", "b", "g", "y", "o"}

	for _, waypoint := range waypointsOrder {
		for i := 0; i < countedWaypoints[waypoint]; i++ {
			instructions += waypoint
		}
	}

	return calculateTravel(instructions)
}

func calculateTravel(instructions string) int {
	currentTravel := waypoints
	travel := 0
	for _, waypoint := range instructions {
		newIndex := strings.LastIndex(currentTravel, string(waypoint))
		if newIndex == -1 || newIndex == 0 {
			currentTravel = currentTravel + waypoints
			newIndex = strings.LastIndex(currentTravel, string(waypoint))
		}

		currentTravel = currentTravel[newIndex:len(currentTravel)]
		travel += newIndex
	}

	return travel
}
