# Martian Robots

A simple Go program which simulates a robot moving about Mars, 
following the given instructions and not falling 
to its demise if it picks up on the scent of a fallen brethren.

Instructions are read from stdin (`os.Stdin`) and should follow the predefined format.

## Structure

`main.go` - Parses input from `os.Stdin` to set up and execute the simulation
`mars.go`, `robot.go` - Holds the application logic for robots and the bounding 'Mars'

## Run Instructions

Go is required to run the application from source code: [Install Go](https://go.dev/doc/install)

Clone this repository: `git clone ...`

In the repository, compile and execute the code:  

```sh
$ go run .
```

Type your input starting with the grid top-right coordinate, followed by the initial coordinates, orientation, followed by the instructions, i.e.:

```
5 5
1 1 E
FLRFLR
```

After the instructions, press enter to get the resulting new position of the robot.

Now input the next robot's initial coordinates, orientation, followed by the instructions.

Press (Ctrl/Cmd)+C to exit.

## Run Sample Instructions

To run the sample instructions, provide the file as input to stdin.

```sh
$ cat example-instructions.txt | go run .
```

## Run tests

To run all tests:

```sh
$ go test .
```