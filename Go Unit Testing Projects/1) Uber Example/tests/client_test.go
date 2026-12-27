package ClientTest

import (
	APIStub "UberExample/src/APIStub"
	"testing"
)

// TestRequestRide ensures the expected value is equal to the returned stub value.
func TestRequestRide(t *testing.T) {
	// Arrange e.g. The Result I'm Expecting.
	expected := "Ride is on it's way!"

	// Act e.g. Call RequestRide.
	result := APIStub.RequestRide()

	// Assert e.g. The RideRequest returned the expected vars value.
	if expected != result {
		t.Errorf("Expected %q, got %q", expected, result)
	} else {
		t.Log("Expected IS EQUAL to Result.")
	}
}
