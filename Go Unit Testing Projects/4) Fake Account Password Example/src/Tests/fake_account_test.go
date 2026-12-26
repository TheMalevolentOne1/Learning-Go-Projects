package FakeAccountTests

import (
	FakeAccounts "FakeAccountsExample/FakeAccountsStore"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestRegisterNewAccount(t *testing.T) {
	// Arrange
	expected := true

	testEmail := "test@test.com"
	testPass := "HelloWorld"

	// Act
	err := FakeAccounts.Register(testEmail, testPass)

	if err != nil {
		t.Fatalf("Registration Failed %v", err)
	} else {
		t.Log("Registration Successful.")
	}

	// Assert
	result := FakeAccounts.Login(testEmail, testPass)

	if !result {
		t.Error("Login Failed.")
	} else {
		t.Log("Login after Registration Successful.")
	}

	if result == expected {
		t.Log("Login Registered and Validated.")
	}
}

func TestLoginExistingAccount(t *testing.T) {
	// Arrange
	expected := true

	fakePlainEmail := "test@test.com"
	fakePlainPass := "Helloworld2"

	fakeHashedPass, err := bcrypt.GenerateFromPassword([]byte(fakePlainPass), 0)

	if err != nil {
		t.Fatalf("Bcrypt Hashing Failed.")
	}

	FakeAccounts.Accounts[fakePlainEmail] = fakeHashedPass

	// Act
	result := FakeAccounts.Login(fakePlainEmail, fakePlainPass)

	// Assert
	if expected != result {
		t.Error("Login Failed.")
	} else {
		t.Log("Login Successful.")
	}
}
