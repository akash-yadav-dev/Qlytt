package auth

import "testing"

func TestPasswordHashRoundTrip(t *testing.T) {
	encoded, err := hashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !verifyPassword("correct horse battery staple", encoded) {
		t.Fatal("expected password to verify")
	}
	if verifyPassword("incorrect password", encoded) {
		t.Fatal("incorrect password verified")
	}
}

func TestValidateAccount(t *testing.T) {
	if err := validateAccount("Qlytt Owner", "owner_admin", "a sufficiently long password"); err != nil {
		t.Fatal(err)
	}
	if err := validateAccount("Q", "bad user", "short"); err == nil {
		t.Fatal("expected invalid account input to fail")
	}
}
