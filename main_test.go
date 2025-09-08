package main

import (
	"testing"
)

func TestSampleCase(t *testing.T) {

	var coordinatesTopRight = "5 3"
	var sampleCases = []struct {
		initialPosition string
		instructions    string
		expectedOutput  string
	}{
		{
			initialPosition: "1 1 E",
			instructions:    "RFRFRFRF",
			expectedOutput:  "1 1 E",
		},
		{
			initialPosition: "3 2 N",
			instructions:    "FRRFLLFFRRFLL",
			expectedOutput:  "3 3 N LOST",
		},
		{
			initialPosition: "0 3 W",
			instructions:    "LLFFFLFLFL",
			expectedOutput:  "2 3 S",
		},
	}

	t.Run("Sample Cases", func(t *testing.T) {
		width, height := parseGridSize(coordinatesTopRight)
		mars := NewMars(width, height)

		for _, sampleCase := range sampleCases {
			posX, posY, orientation := parseRobotInitialPosition(sampleCase.initialPosition)
			robot := mars.AddRobot(posX, posY, orientation)
			robot.ExecuteInstructions(sampleCase.instructions)
			output := getRobotOutput(robot)
			if output != sampleCase.expectedOutput {
				t.Errorf("Expected output: %s, got: %s", sampleCase.expectedOutput, output)
			}
		}
	})
}
