package usecases_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/hollyhox-21/bank_system/internal/usecases"
	"github.com/hollyhox-21/bank_system/internal/usecases/mocks"
)

func TestInfoKeyRate_Success(t *testing.T) {
	rates := mocks.NewMockRateProvider(t)
	rates.EXPECT().KeyRate(mock.Anything).Return(14.5, nil).Once()
	info := usecases.NewInfoUsecase(rates)

	rate, err := info.KeyRate(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 14.5, rate)
}

func TestInfoKeyRate_PropagatesError(t *testing.T) {
	rates := mocks.NewMockRateProvider(t)
	rates.EXPECT().KeyRate(mock.Anything).Return(0, errors.New("cbr unavailable")).Once()
	info := usecases.NewInfoUsecase(rates)

	_, err := info.KeyRate(context.Background())
	require.Error(t, err)
}
