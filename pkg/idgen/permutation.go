package idgen

import (
	"github.com/moeghifar/mainecoon/symmetric/ff1"
)

type Permutation interface {
	Encrypt(value string) (string, error)
	Decrypt(value string) (string, error)
}

type FF1Permutation struct {
	key      []byte
	tweak    []byte
	alphabet ff1.Alphabet
}

func NewFF1Permutation(key, tweak []byte) (*FF1Permutation, error) {
	if len(key) != 32 {
		return nil, ErrInvalidKey
	}
	if len(tweak) > 256 {
		return nil, ErrInvalidTweak
	}
	return &FF1Permutation{
		key:      key,
		tweak:    tweak,
		alphabet: Base62Alphabet,
	}, nil
}

func (fp *FF1Permutation) Encrypt(value string) (string, error) {
	_, err := NewBase62Codec().Decode(value)
	if err != nil {
		return "", err
	}
	return ff1.Encrypt(fp.key, value, fp.tweak, fp.alphabet)
}

func (fp *FF1Permutation) Decrypt(value string) (string, error) {
	v, err := ff1.Decrypt(fp.key, value, fp.tweak, fp.alphabet)
	if err != nil {
		return "", err
	}
	if _, err := NewBase62Codec().Decode(v); err != nil {
		return "", err
	}
	return v, nil
}
