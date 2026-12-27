package ControllerTests

import (
	ControllerMock "ControllerExample/src/Controller"
	"ControllerExample/src/DoorMock"
	"ControllerExample/src/WindowMock"
	"testing"
)

// Mocks purpose is to test and ensure interactivity of dependencies i.e. the mock objects.

func TestControllerOpensDoor(t *testing.T) {
	// Arrange
	expected := true

	newDoor := DoorMock.Door{} // New Door.

	c := ControllerMock.Controller{Door: &newDoor, Window: &WindowMock.Window{}}

	// Act
	c.OpenDoor()

	// Assert
	result := newDoor.IsOpened

	if expected != result {
		t.Errorf("expected %t, got %t", expected, result)
	}
}
