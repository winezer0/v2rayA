package service

import (
	"fmt"

	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/pkg/server/jwt"
)

func Login(username, password string) (token string, err error) {
	if !IsValidAccount(username, password) {
		return "", common.Coded("WRONG_CREDENTIALS", fmt.Errorf("wrong username or password"), nil)
	}
	return issueSessionToken(username)
}

// LoginLocally creates a standard session for the first configured account.
// Callers must restrict access to this helper to eligible local requests.
func LoginLocally() (token string, err error) {
	accounts, err := configure.GetAccounts()
	if err != nil {
		return "", err
	}
	if len(accounts) == 0 {
		return "", fmt.Errorf("no account is available for local login")
	}
	return issueSessionToken(accounts[0][0])
}

func issueSessionToken(username string) (token string, err error) {
	dur := jwt.SessionLifetime
	return jwt.MakeJWT(map[string]string{
		"uname": username,
	}, &dur)
}

func IsValidAccount(username, password string) bool {
	pwd, err := configure.GetPasswordOfAccount(username)
	if err != nil {
		return false
	}
	return common.CheckPassword(password, pwd)
}

func Register(username, password string) (token string, err error) {
	if configure.ExistsAccount(username) {
		return "", common.Coded("USERNAME_TAKEN", fmt.Errorf("username %q is already taken", username), map[string]interface{}{"username": username})
	}
	err = configure.SetAccount(username, common.CryptoPwd(password))
	if err != nil {
		return
	}
	return Login(username, password)
}

func ValidPasswordLength(password string) (bool, error) {
	if len(password) >= 6 && len(password) <= 32 {
		return true, nil
	} else {
		return false, fmt.Errorf("length of password should be between 6 and 32")
	}
}
