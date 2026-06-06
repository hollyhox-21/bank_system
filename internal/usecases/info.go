package usecases

import "context"

type InfoUsecase struct {
	rates RateProvider
}

func NewInfoUsecase(rates RateProvider) *InfoUsecase {
	return &InfoUsecase{rates: rates}
}

func (u *InfoUsecase) KeyRate(ctx context.Context) (float64, error) {
	ctx, span := startUsecaseSpan(ctx, "KeyRate")
	defer span.End()

	return u.rates.KeyRate(ctx)
}
