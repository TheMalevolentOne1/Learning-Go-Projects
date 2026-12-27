package ControllerTests

import (
	ControllerMock "ControllerExample/src/ControllerMock"
	"testing"
)

func TestControllerOpensDoor(t *testing.T) {
	// Arrange
	expected := true

	// Act
	result := ControllerMock.OpenDoor()

	// Assert
	if result != expected {
		t.Errorf("expected %t got %t", expected, result)
	}
}

func TestControllerClosesDoor(t *testing.T) {
	// Arrange
	expected := false

	// Act
	result := ControllerMock.CloseDoor()

	// Assert
	if result != expected {
		t.Errorf("expected %t got %t", expected, result)
	}
}

func TestControllerOpensWindow(t *testing.T) {
	// Arrange
	expected := true

	// Act
	result := ControllerMock.OpenWindow()

	// Assert
	if result != expected {
		t.Errorf("expected %t got %t", expected, result)
	}
}

func TestControllerClosesWindow(t *testing.T) {
	// Arrange
	expected := false

	// Act
	result := ControllerMock.CloseWindow()

	// Assert
	if result != expected {
		t.Errorf("expected %t got %t", expected, result)
	}
}
