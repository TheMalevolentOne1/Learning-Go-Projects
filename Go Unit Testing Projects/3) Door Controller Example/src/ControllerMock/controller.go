package ControllerMock

import (
	"ControllerExample/src/DoorMock"
	"ControllerExample/src/WindowMock"
)

func OpenDoor() bool {
	return DoorMock.Open()
}

func CloseDoor() bool {
	return DoorMock.Close()
}

func OpenWindow() bool {
	return WindowMock.Open()
}

func CloseWindow() bool {
	return WindowMock.Close()
}
