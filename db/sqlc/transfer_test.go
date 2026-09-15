package sqlc

import (
	"context"
	"testing"
	"time"

	"github.com/SerhiiKhyzhko/simplebank/util"
	"github.com/stretchr/testify/require"
)

func createRandomTransfer(t *testing.T, acc1 Account, acc2 Account) Transfer {
	args := CreateTransferParams{
		FromAccountID: acc1.ID,
		ToAccountID: acc2.ID,
		Amount: util.RandomBalance(),
	}

	transfer, err := testQueries.CreateTransfer(context.Background(), args)
	require.NoError(t, err)
	require.NotEmpty(t, transfer)

	require.Equal(t, transfer.FromAccountID, acc1.ID)
	require.Equal(t, transfer.ToAccountID, acc2.ID)
	require.Equal(t, transfer.Amount, args.Amount)
	require.NotZero(t, transfer.ID)
	require.NotZero(t, transfer.CreatedAt)

	return transfer
}

func TestCreateTransfer(t *testing.T) {
	account1, account2 := createRandomAccounnt(t), createRandomAccounnt(t)
	createRandomTransfer(t, account1, account2)
}

func TestGetTransfer(t *testing.T) {
	account1, account2 := createRandomAccounnt(t), createRandomAccounnt(t)
	transfer1 := createRandomTransfer(t, account1, account2)
	transfer2, err := testQueries.GetTransfer(context.Background(), transfer1.ID)
	require.NoError(t, err)
	require.NotEmpty(t, transfer2)

	require.Equal(t, transfer2.FromAccountID, transfer1.FromAccountID)
	require.Equal(t, transfer2.ToAccountID, transfer1.ToAccountID)
	require.Equal(t, transfer2.Amount, transfer1.Amount)
	require.Equal(t, transfer2.ID, transfer1.ID)
	require.WithinDuration(t, transfer2.CreatedAt.Time, transfer1.CreatedAt.Time, time.Second)
}

func TestListTransfer(t *testing.T) {
	account1, account2 := createRandomAccounnt(t), createRandomAccounnt(t)
	for i := 0; i < 10; i++ {
		createRandomTransfer(t, account1, account2)
	}

	args := ListTrnsferParams{
		FromAccountID: account1.ID,
		ToAccountID: account2.ID,
		Offset: 5,
		Limit: 5,
	}
	transfers, err := testQueries.ListTrnsfer(context.Background(), args)
	require.NoError(t, err)
	require.Len(t, transfers, 5)

	for _, transfer := range transfers {
		require.NotEmpty(t, transfer)
		require.Equal(t, args.FromAccountID, transfer.FromAccountID)
		require.Equal(t, args.ToAccountID, transfer.ToAccountID)
	}
}