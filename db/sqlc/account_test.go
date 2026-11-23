package sqlc

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/SerhiiKhyzhko/simplebank/util"
	"github.com/stretchr/testify/require"
)

func createRandomAccounnt(t *testing.T) Account {
	user := createRandomUser(t)

	arg := CreateAccountParams{
		Owner:   user.Username,
		Balance: util.RandomBalance(),
		Currency: util.RandomCurrency(),
	}

	account, err := testQueries.CreateAccount(context.Background(), arg)
	require.NoError(t, err)
	require.NotEmpty(t, account)

	require.Equal(t, arg.Owner, account.Owner)
	require.Equal(t, arg.Balance, account.Balance)
	require.Equal(t, arg.Currency, account.Currency)
	require.NotZero(t, account.ID)
	require.NotZero(t, account.CreatedAt)

	return account
}

func TestCreateAccount(t *testing.T) {
	createRandomAccounnt(t)
}

func TestGetAccount(t *testing.T) {
	account1 := createRandomAccounnt(t)
	account2, err := testQueries.GetAccount(context.Background(), account1.ID)
	require.NoError(t, err)
	require.NotEmpty(t, account2)

	require.Equal(t, account1.ID, account2.ID)
	require.Equal(t, account1.Owner, account2.Owner)
	require.Equal(t, account1.Balance, account2.Balance)
	require.Equal(t, account1.Currency, account2.Currency)
	require.WithinDuration(t, account1.CreatedAt.Time, account2.CreatedAt.Time, time.Second)
}

func TestUpdateAccount(t *testing.T) {
	account1 := createRandomAccounnt(t)
	args := UpdateAccountParams{
		ID: account1.ID,
		Balance: util.RandomBalance(),
		Owner: account1.Owner,
	}

	account2, err := testQueries.UpdateAccount(context.Background(), args)
	require.NoError(t, err)
	require.NotEmpty(t, account2)

	require.Equal(t, account1.ID, account2.ID)
	require.Equal(t, account1.Owner, account2.Owner)
	require.Equal(t, args.Balance, account2.Balance)
	require.Equal(t, account1.Currency, account2.Currency)
	require.WithinDuration(t, account1.CreatedAt.Time, account2.CreatedAt.Time, time.Second)
}

func TestDeleteAccount(t *testing.T) {
	account1 := createRandomAccounnt(t)
	args := DeleteAccountParams{
		ID: account1.ID,
		Owner: account1.Owner,
	}
	err := testQueries.DeleteAccount(context.Background(), args)
	require.NoError(t, err)

	account2, err := testQueries.GetAccount(context.Background(), account1.ID)
	require.Error(t, err)
	require.ErrorContains(t, sql.ErrNoRows, err.Error())
	require.Empty(t, account2)
}

func TestListAccount(t *testing.T) {
	var lastAccount Account
	for i :=0; i < 10; i++ {
		lastAccount = createRandomAccounnt(t)
	}

	args := ListAccountParams{
		Owner: lastAccount.Owner,
		Offset: 0,
		Limit: 5,
	}
	accounts, err := testQueries.ListAccount(context.Background(), args)
	require.NoError(t, err)
	require.NotEmpty(t, accounts)

	for _, account := range accounts {
		require.NotEmpty(t, account)
		require.Equal(t, lastAccount.Owner, account.Owner)
	}
}