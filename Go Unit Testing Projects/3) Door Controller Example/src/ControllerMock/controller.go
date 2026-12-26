package ControllerMock

import (
	"ControllerExample/DoorMock"
	"ControllerExample/WindowMock"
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
