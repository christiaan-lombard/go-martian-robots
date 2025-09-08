package main

import (
	"testing"
)

func TestRobot_MoveForward_WithScent(t *testing.T) {
	mars := NewMars(5, 5)

	// create robot lost at position (2, 4)
	lostRobot := mars.AddRobot(2, 4, OrientNorth)
	lostRobot.MoveForward()

	// create robot at the same position
	robot := mars.AddRobot(2, 4, OrientNorth)
	robot.MoveForward()

	// robot should have ignored the instruction
	if robot.IsLost {
		t.Error("MoveForward() should not make robot lost if smelling another robot")
	}
	if robot.PosX != 2 || robot.PosY != 4 {
		t.Errorf("MoveForward() should not move robot if smelling another robot, got (%d, %d)", robot.PosX, robot.PosY)
	}
}

func TestRobot_ExecuteInstructions(t *testing.T) {
	mars := NewMars(5, 5)

	tests := []struct {
		name           string
		instructions   string
		initialX       int
		initialY       int
		initialOrient  Orientation
		expectedX      int
		expectedY      int
		expectedOrient Orientation
		expectedLost   bool
	}{
		{
			name:           "simple forward",
			instructions:   "F",
			initialX:       2,
			initialY:       2,
			initialOrient:  OrientNorth,
			expectedX:      2,
			expectedY:      3,
			expectedOrient: OrientNorth,
			expectedLost:   false,
		},
		{
			name:           "turn and move",
			instructions:   "RF",
			initialX:       2,
			initialY:       2,
			initialOrient:  OrientNorth,
			expectedX:      3,
			expectedY:      2,
			expectedOrient: OrientEast,
			expectedLost:   false,
		},
		{
			name:           "complex sequence",
			instructions:   "RFRFRFRF",
			initialX:       2,
			initialY:       2,
			initialOrient:  OrientNorth,
			expectedX:      2,
			expectedY:      2,
			expectedOrient: OrientNorth,
			expectedLost:   false,
		},
		{
			name:           "move out of bounds",
			instructions:   "FFFFF",
			initialX:       2,
			initialY:       2,
			initialOrient:  OrientNorth,
			expectedX:      2,
			expectedY:      4,
			expectedOrient: OrientNorth,
			expectedLost:   true,
		},
		{
			name:           "empty instructions",
			instructions:   "",
			initialX:       2,
			initialY:       2,
			initialOrient:  OrientNorth,
			expectedX:      2,
			expectedY:      2,
			expectedOrient: OrientNorth,
			expectedLost:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			robot := mars.AddRobot(tt.initialX, tt.initialY, tt.initialOrient)
			robot.IsLost = false // Reset lost status

			robot.ExecuteInstructions(tt.instructions)

			if robot.PosX != tt.expectedX {
				t.Errorf("ExecuteInstructions(%s) PosX = %v, want %v", tt.instructions, robot.PosX, tt.expectedX)
			}
			if robot.PosY != tt.expectedY {
				t.Errorf("ExecuteInstructions(%s) PosY = %v, want %v", tt.instructions, robot.PosY, tt.expectedY)
			}
			if robot.Orientation != tt.expectedOrient {
				t.Errorf("ExecuteInstructions(%s) Orientation = %v, want %v", tt.instructions, robot.Orientation, tt.expectedOrient)
			}
			if robot.IsLost != tt.expectedLost {
				t.Errorf("ExecuteInstructions(%s) IsLost = %v, want %v", tt.instructions, robot.IsLost, tt.expectedLost)
			}
		})
	}
}
