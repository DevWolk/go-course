package main

import (
	"fmt"
	"time"
)

// main drives the robot through the three steps with commands from the
// tests. Every robot starts facing Dir(0), which the tests call N. Channels
// are buffered and each wait gives up after a second, so Run ends even
// before the steps are written.
func main() {
	// Step 1: one global robot.
	fmt.Printf("start: at %d,%d facing %v\n", Step1Robot.X, Step1Robot.Y, Step1Robot.Dir)
	for _, move := range []struct {
		name string
		do   func()
	}{
		{"Advance", Advance},
		{"Right", Right},
		{"Advance", Advance},
		{"Left", Left},
		{"Left", Left},
	} {
		move.do()
		fmt.Printf("%s(): at %d,%d facing %v\n", move.name, Step1Robot.X, Step1Robot.Y, Step1Robot.Dir)
	}

	// Step 2: a robot and a room talk over channels.
	room := Rect{Min: Pos{1, 1}, Max: Pos{2, 2}}
	script := "ARALA"
	cmd := make(chan Command, len(script))
	act := make(chan Action, len(script))
	report := make(chan Step2Robot, 1)
	go StartRobot(cmd, act)
	go Room(room, Step2Robot{Pos: Pos{1, 1}}, act, report)
	for i := range len(script) {
		cmd <- Command(script[i])
	}
	close(cmd)
	select {
	case robot := <-report:
		fmt.Printf("step 2, %q in room %v from 1,1: at %v facing %v\n", script, room, robot.Pos, robot.Dir)
	case <-time.After(time.Second):
		fmt.Println("step 2: no report from Room within a second")
	}

	// Step 3: a robot runs a script and the room logs what goes wrong.
	script = "ARAA"
	act3 := make(chan Action3, len(script)+1)
	rep := make(chan []Step3Robot, 1)
	logs := make(chan string, 10)
	go Room3(room, []Step3Robot{{Name: "Robbie", Step2Robot: Step2Robot{Pos: Pos{1, 1}}}}, act3, rep, logs)
	go StartRobot3("Robbie", script, act3, logs)
	select {
	case robots := <-rep:
		for _, robot := range robots {
			fmt.Printf("step 3, %q: %s at %v facing %v\n", script, robot.Name, robot.Pos, robot.Dir)
		}
	case <-time.After(time.Second):
		fmt.Println("step 3: no report from Room3 within a second")
	}
	for range len(logs) {
		fmt.Printf("log: %s\n", <-logs)
	}
}
