package main

// See defs.go for other definitions

// Step 1
// Define N, E, S, W here.

func Right() {
	// TODO: implement
}

func Left() {
	// TODO: implement
}

func Advance() {
	// TODO: implement
}

func (d Dir) String() string {
	return "" // TODO: implement
}

// Step 2
// Define Action type here.
type Action byte

func StartRobot(command chan Command, action chan Action) {
	// TODO: implement
}

func Room(extent Rect, robot Step2Robot, action chan Action, report chan Step2Robot) {
	// TODO: implement
}

// Step 3
// Define Action3 type here.
type Action3 struct {
	// TODO: add the fields
}

func StartRobot3(name, script string, action chan Action3, log chan string) {
	// TODO: implement
}

func Room3(extent Rect, robots []Step3Robot, action chan Action3, rep chan []Step3Robot, log chan string) {
	// TODO: implement
}
