package FakeAccountTests

import (
	FakeAccounts "FakeAccountsExample/src"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestRegisterNewAccount(t *testing.T) {
	// Arrange
	testEmail := "test@test.com"
	testPass := "HelloWorld"

	// Act
	err := FakeAccounts.Register(testEmail, testPass)

	if err != nil {
		t.Fatalf("Registration Failed %v", err)
	}

	defer delete(FakeAccounts.Accounts, testEmail) // Clean-Up Test Email from Accounts.

	// Assert
	result := FakeAccounts.Login(testEmail, testPass)

	if !result {
		t.Error("Login Failed.")
	} else {
		t.Log("Login after Registration Successful.")
	}

}

func TestLoginExistingAccount(t *testing.T) {
	// Arrange
	fakePlainEmail := "test@test.com"
	fakePlainPass := "Helloworld2"

	fakeHashedPass, err := bcrypt.GenerateFromPassword([]byte(fakePlainPass), bcrypt.DefaultCost)

	if err != nil {
		t.Fatalf("Bcrypt Hashing Failed: %v", err)
	}

	// add the test account into the accounts for login
	FakeAccounts.Accounts[fakePlainEmail] = fakeHashedPass

	defer delete(FakeAccounts.Accounts, fakePlainEmail) // Clean-Up Test Email from Accounts.

	// Act
	result := FakeAccounts.Login(fakePlainEmail, fakePlainPass)

	// Assert
	if !result {
		t.Error("Login Failed.")
	}

}
