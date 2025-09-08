package main

type Robot struct {
	PosX, PosY  int
	Orientation Orientation
	IsLost      bool
	mars        *Mars
}

type Orientation int

const (
	OrientNorth Orientation = iota
	OrientEast
	OrientSouth
	OrientWest
)

var orientationSymbol = map[Orientation]string{
	OrientNorth: "N",
	OrientEast:  "E",
	OrientSouth: "S",
	OrientWest:  "W",
}

var symbolOrientation = map[string]Orientation{
	"N": OrientNorth,
	"E": OrientEast,
	"S": OrientSouth,
	"W": OrientWest,
}

func (o Orientation) String() string {
	return orientationSymbol[o]
}

func (robot *Robot) ExecuteInstructions(instructions string) {
	for _, instruction := range instructions {
		robot.ExecuteInstruction(instruction)
		if robot.IsLost {
			return
		}
	}
}

func (robot *Robot) ExecuteInstruction(instruction rune) {
	switch instruction {
	case 'L':
		robot.RotateLeft()
	case 'R':
		robot.RotateRight()
	case 'F':
		robot.MoveForward()
	}
}

func (robot *Robot) RotateLeft() {
	robot.Orientation = (robot.Orientation + 3) % 4
}

func (robot *Robot) RotateRight() {
	robot.Orientation = (robot.Orientation + 1) % 4
}

func (robot *Robot) MoveForward() {

	PosX, PosY := robot.PosX, robot.PosY

	switch robot.Orientation {
	case OrientNorth:
		PosY += 1
	case OrientEast:
		PosX += 1
	case OrientSouth:
		PosY -= 1
	case OrientWest:
		PosX -= 1
	}

	if robot.mars.InBounds(PosX, PosY) {
		robot.PosX, robot.PosY = PosX, PosY
	} else {
		// Check for lost robot 'scent'
		// and ignore instruction leading to same demise
		for _, otherBot := range robot.mars.Robots {
			if otherBot.IsLost &&
				otherBot.PosX == robot.PosX &&
				otherBot.PosY == robot.PosY {
				return
			}
		}
		robot.IsLost = true
	}

}
