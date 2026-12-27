package DatabaseHandlerTests

import (
	DatabaseHandler "DatabaseHandlerStubExample/src/DatabaseStub"
	"testing"
)

// TestSaveOrder ensures that the DatabaseHandler Stub returns the expected value
func TestSaveOrder(t *testing.T) {
	// Arrange
	expected := "success"

	// Act
	db := DatabaseHandler.Database{}
	newOrder := DatabaseHandler.Order{}
	result := DatabaseHandler.SaveOrder(db, newOrder)

	// Assert
	if expected != result {
		t.Errorf("expected %q received %q", expected, result)
	} else {
		t.Log("Success")
	}
}
