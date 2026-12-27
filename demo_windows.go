package main

import (
	"crypto/sha1"
	"encoding/base32"
)

// demoAccounts are the accounts of --demo, for a screenshot without the real
// ones: their secrets are made from their names and open nothing. The saved
// accounts and settings are not read, and nothing is saved.
func demoAccounts() []Account {
	accounts := []Account{
		{Issuer: "Example Mail", AccountName: "sam@example.com", Digits: 6, Period: 30},
		{Issuer: "Example Bank", AccountName: "sam", Digits: 8, Period: 60},
		{Issuer: "Git Hosting", AccountName: "sam-dev", Digits: 6, Period: 30},
		{Issuer: "Cloud Console", AccountName: "admin@example.org", Digits: 6, Period: 30},
		{Issuer: "Web Shop", AccountName: "sam@example.com", Digits: 6, Period: 30},
	}
	for i := range accounts {
		a := &accounts[i]
		sum := sha1.Sum([]byte("otp4win demo " + a.Issuer))
		a.ID, a.Algorithm, a.Secret = newID(), "SHA1", base32.StdEncoding.EncodeToString(sum[:])
	}
	return accounts
}
