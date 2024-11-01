package health

import "context"

type HealthRepoMock struct {
}

func (r *HealthRepoMock) Save(ctx context.Context) error {
	return nil
}

func NewHealthRepoMock() *HealthRepoMock {
	return &HealthRepoMock{}
}
