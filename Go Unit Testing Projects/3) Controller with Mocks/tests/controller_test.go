package ControllerTests

import (
	ControllerMock "ControllerExample/src/Controller"
	"ControllerExample/src/DoorMock"
	"ControllerExample/src/WindowMock"
	"testing"
)

// Mocks purpose is to test and ensure interactivity of dependencies i.e. the mock objects.

func TestControllerOpensDoor(t *testing.T) {
	// Arrange (initialise test dependencies, objects and expected values)
	expected := true

	newTestDoor := DoorMock.Door{} // New Door to Test.

	c := ControllerMock.Controller{Door: &newTestDoor, Window: &WindowMock.Window{}}

	// Act (execute the functionality being tested)
	c.OpenDoor()

	// Assert (verify the actual outcome matches the expected outcome)
	result := newTestDoor.IsOpen

	if expected != result {
		t.Errorf("expected %t, got %t", expected, result)
	} else {
		t.Log("Test Controller Opens Door Success")
	}
}

func TestControllerClosesDoor(t *testing.T) {
	// Arrange
	expected := false

	newTestDoor := DoorMock.Door{IsOpen: true} // Already Open

	c := ControllerMock.Controller{Door: &newTestDoor, Window: &WindowMock.Window{}}

	// Act
	c.CloseDoor()

	// Assert
	result := newTestDoor.IsOpen

	if expected != result {
		t.Errorf("expected %t, got %t", expected, result)
	} else {
		t.Log("Test Controller Closes Door Success")
	}
}
func TestControllerOpensWindow(t *testing.T) {
	// Arrange
	expected := true

	newTestWindow := WindowMock.Window{}

	c := ControllerMock.Controller{Door: &DoorMock.Door{}, Window: &newTestWindow}

	// Act
	c.OpenWindow()

	// Assert
	result := newTestWindow.IsOpen

	if expected != result {
		t.Errorf("expected %t, got %t", expected, result)
	} else {
		t.Log("Test Controller Opens Window Success")
	}

}

func TestControllerClosesWindow(t *testing.T) {
	// Arrange
	expected := false

	newTestWindow := WindowMock.Window{IsOpen: true} // Already Open

	c := ControllerMock.Controller{Door: &DoorMock.Door{}, Window: &newTestWindow}

	// Act
	c.CloseWindow()

	// Assert
	result := newTestWindow.IsOpen

	if expected != result {
		t.Errorf("expected %t, got %t", expected, result)
	} else {
		t.Log("Test Controller Closes Window Success")
	}
}
