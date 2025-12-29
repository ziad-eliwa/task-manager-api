package hashing

import "golang.org/x/crypto/bcrypt"

type Password struct {
	Plaintext *string
	Hash      []byte
}

func (p * Password) Set(plaintextPassword string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(plaintextPassword),12)

	if err != nil {
		return err
	}

	p.Plaintext = &plaintextPassword
	p.Hash = hash
	return nil 
}

func (p *Password) MatchPassword(hash []byte) (bool, error) {
	err := bcrypt.CompareHashAndPassword(hash,[]byte(*p.Plaintext))

	if err != nil {
		if err == bcrypt.ErrMismatchedHashAndPassword {
			return false, err 
		} else {
			return false, err
		}
	}
	return true, nil 
}
