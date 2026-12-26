package FakeAccounts

import "golang.org/x/crypto/bcrypt"

var Accounts = make(map[string][]byte)

func Login(email string, password string) bool {
	if Accounts[email] == nil {
		return false
	} else {
		err := bcrypt.CompareHashAndPassword(Accounts[email], []byte(password))

		if err != nil {
			return false
		}

		return true
	}
}

func Register(email string, password string) error {
	hashedPass, err := bcrypt.GenerateFromPassword([]byte(password), 0)

	if err != nil {
		return err
	}

	Accounts[email] = hashedPass
	return nil
}
