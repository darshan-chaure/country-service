type MockClient struct{}

func (m *MockClient) GetCountry(ctx context.Context, name string) (*model.Country, error) {
	return &model.Country{Name: name}, nil
}