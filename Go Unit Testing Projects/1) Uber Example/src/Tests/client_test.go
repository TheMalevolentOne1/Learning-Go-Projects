package ClientTest

import (
	APIStub "UberExample/APIStub"
	"testing"
)

/* Reminder about Good Testing Practices.
Think about AAA (Arrange, Act, Assert)

Arrange - What do I need before testing?
Act	- What am I testing? The return value, for the RequestRide call.
Assert - How do I know it worked? The returned value will be equal to the expected value.
*/

func TestRequestRide(t *testing.T) {
	// Arrange e.g. The Result I'm Expecting.
	expected := "Ride is on it's way!"

	// Act e.g. Call RequestRide.
	result := APIStub.RequestRide()

	// Assert e.g. The RideRequest returned the expected vars value.
	if expected != result {
		t.Errorf("Expected %q, got %q", expected, result) // example of testing Error
	}

	t.Log("Expected IS EQUAL to Result.")
}
