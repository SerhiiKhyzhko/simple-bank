package token

import (
	"fmt"
	"testing"
	"time"

	"github.com/SerhiiKhyzhko/simplebank/util"
	"github.com/stretchr/testify/require"
)

func TestPasetoMaker(t *testing.T) {
	maker, err := NewPasetoMaker(util.GetRandomString(32))
	require.NoError(t, err)

	username := util.RandomOwner(5)
	duration := time.Minute

	issuedAt := time.Now()
	expiredAt := issuedAt.Add(duration)

	token, err := maker.CreateToken(username, duration)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	payload, err := maker.VerifyToken(token)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	require.NotZero(t, payload.ID)
	require.Equal(t, username, payload.Username)
	require.WithinDuration(t, issuedAt, payload.IssuedAt, time.Second)
	require.WithinDuration(t, expiredAt, payload.ExpiredAt, time.Second)
}

func TestExpiredPasetoToken(t *testing.T) {
	maker, err := NewPasetoMaker(util.GetRandomString(32))
	require.NoError(t, err)

	token, err := maker.CreateToken(util.RandomOwner(5), -time.Minute)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	payload, err := maker.VerifyToken(token)
	require.Error(t, err)
	require.EqualError(t, err, ErrExpiredToken.Error())
	require.Nil(t, payload)
}

func TestInvalidPasetoTokenLength(t *testing.T) {
	key1, key2 := util.GetRandomString(31), util.GetRandomString(33)
	_, err1 := NewPasetoMaker(key1)
	_, err2 := NewPasetoMaker(key2)
	require.Error(t, err1)
	require.ErrorContains(t, err1, fmt.Sprintf("key length incorrect (%d)", len(key1)))
	require.Error(t, err2)
	require.ErrorContains(t, err2, fmt.Sprintf("key length incorrect (%d)", len(key2)))
}
