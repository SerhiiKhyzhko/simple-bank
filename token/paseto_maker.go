package token

import (
	"errors"
	"time"

	"aidanwoods.dev/go-paseto"
	"github.com/google/uuid"
)

type PasetoMaker struct {
	symmetricKey paseto.V4SymmetricKey
}

func NewPasetoMaker(symmetricKey string) (Maker, error) {
	key, err := paseto.V4SymmetricKeyFromBytes([]byte(symmetricKey))
	if err != nil {
		return nil, err
	}

	maker := PasetoMaker{
		symmetricKey: key,
	}
	return &maker, nil
}

func (maker *PasetoMaker) CreateToken(username string, duration time.Duration) (string, error) {
	payload, err := NewPayload(username, duration)
	if err != nil {
		return "", err
	}

	token := paseto.NewToken()
	token.SetString("username", payload.Username)
	token.SetString("id", payload.ID.String())
	token.SetIssuedAt(payload.IssuedAt)
	token.SetNotBefore(payload.IssuedAt)
	token.SetExpiration(payload.ExpiredAt)

	encryptedToken := token.V4Encrypt(maker.symmetricKey, nil)
	return encryptedToken, nil
}

func (maker *PasetoMaker) VerifyToken(tokenString string) (*Payload, error) {
	parser := paseto.NewParser()
	parser.AddRule(paseto.NotExpired(), paseto.NotBeforeNbf())

	token, err := parser.ParseV4Local(maker.symmetricKey, tokenString, nil)
	if err != nil {
		var ruleError paseto.RuleError
		if errors.As(err, &ruleError) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	payload := &Payload{}

	err = token.Get("username", &payload.Username)
	if err != nil {
		return nil, ErrInvalidToken
	}

	var idStr string
	if err := token.Get("id", &idStr); err != nil {
		return nil, ErrInvalidToken
	}
	payload.ID, err = uuid.Parse(idStr)
	if err != nil {
		return nil, ErrInvalidToken
	}

	payload.IssuedAt, err = token.GetIssuedAt()
	if err != nil {
		return nil, ErrInvalidToken
	}

	payload.ExpiredAt, err = token.GetExpiration()
	if err != nil {
		return nil, ErrInvalidToken
	}

	return payload, nil
}
