package main

import "lesson/pic"

type Image struct{}

func main() {
	m := Image{}
	pic.ShowImage(m)
}
