package storebox

import "context"

type MockStore struct {
}

func (m MockStore) Put(ctx context.Context, key, value []byte) error {

	return nil
}

func (m MockStore) Get(ctx context.Context, key []byte) ([]byte, error) {

	return nil, nil
}

func (m MockStore) Del(ctx context.Context, key []byte) error {
	return nil
}
