package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	var scanner = bufio.NewScanner(os.Stdin)
	var i = 0
	var awaitInstruction = false
	var currentBot *Robot

	var mars = NewMars(1, 1)

	for scanner.Scan() {
		i++
		line := strings.TrimSpace(scanner.Text())

		if len(line) == 0 {
			continue
		}

		// first line expected to be grid coordinates input
		if i == 1 {
			mars.Width, mars.Height = parseGridSize(line)
			continue
		}

		if !awaitInstruction {
			// parse robot initial position
			posX, posY, orientation := parseRobotInitialPosition(line)
			currentBot = mars.AddRobot(posX, posY, orientation)
			awaitInstruction = true
		} else {
			// parse and execute instructions
			currentBot.ExecuteInstructions(line)
			fmt.Println(getRobotOutput(currentBot))
			awaitInstruction = false
		}

	}

}

func parseGridSize(line string) (int, int) {
	parts := strings.Split(line, " ")
	coorX, _ := strconv.Atoi(parts[0])
	coorY, _ := strconv.Atoi(parts[1])
	// coordinates are 0-indexed, add 1 to get the actual size
	return coorX + 1, coorY + 1
}

func parseRobotInitialPosition(line string) (int, int, Orientation) {
	parts := strings.Split(line, " ")
	posX, _ := strconv.Atoi(parts[0])
	posY, _ := strconv.Atoi(parts[1])
	orientation := symbolOrientation[parts[2]]
	return posX, posY, orientation
}

func getRobotOutput(robot *Robot) string {
	lostOut := ""
	if robot.IsLost {
		lostOut = " LOST"
	}
	return fmt.Sprintf(
		"%d %d %s%s",
		robot.PosX, robot.PosY,
		robot.Orientation.String(),
		lostOut)
}
