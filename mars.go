package main

type Mars struct {
	Width, Height int
	Robots        []*Robot
}

func NewMars(width int, height int) *Mars {
	return &Mars{
		Width:  width,
		Height: height,
		Robots: []*Robot{},
	}
}

func (mars *Mars) AddRobot(posX int, posY int, orientation Orientation) *Robot {
	robot := Robot{
		PosX:        posX,
		PosY:        posY,
		Orientation: orientation,
		IsLost:      false,
		mars:        mars,
	}

	robot.IsLost = !mars.InBounds(posX, posY)
	mars.Robots = append(mars.Robots, &robot)

	return &robot
}

func (mars *Mars) InBounds(posX int, posY int) bool {
	return !(posX < 0 || posY < 0 ||
		posY >= mars.Height ||
		posX >= mars.Width)
}
