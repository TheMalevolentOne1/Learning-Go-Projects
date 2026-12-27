package Controller

import (
	"ControllerExample/src/DoorMock"
	"ControllerExample/src/WindowMock"
)

type Controller struct {
	Door   *DoorMock.Door
	Window *WindowMock.Window
}

func (c *Controller) OpenDoor() { // Use a method receiver instead of standalone function
	DoorMock.Open(c.Door)
}

func (c *Controller) CloseDoor() {
	DoorMock.Close(c.Door)
}

func (c *Controller) OpenWindow() {
	WindowMock.Open(c.Window)
}

func (c *Controller) CloseWindow() {
	WindowMock.Close(c.Window)
}
