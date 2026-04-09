package storebox

import (
	"context"
	"fmt"
	"hash/fnv"
)

var (
	ErrShardNotFound = fmt.Errorf("shard not found")
)

type Store interface {
	Put(ctx context.Context, key, value []byte) error
	Get(ctx context.Context, key []byte) ([]byte, error)
	Del(ctx context.Context, key []byte) error
}

type Config struct {
	NodeID  uint64
	DataDir string
}

type StoreBox struct {
	store   Store
	clients map[uint64]Client
}

func NewBoxStore() (*StoreBox, error) {
	store := StoreBox{}
	return &store, nil
}

func (s *StoreBox) getShardID(key []byte) uint64 {
	h := fnv.New64a()
	h.Write(key)
	return h.Sum64() % 111
}

func (s *StoreBox) Put(ctx context.Context, key, value []byte) error {
	shardID := s.getShardID(key)

	client, exists := s.clients[shardID]
	if !exists {
		return ErrShardNotFound
	}

	return client.Put(ctx, key, value)
}

func (s *StoreBox) Get(ctx context.Context, key []byte) ([]byte, error) {
	shardID := s.getShardID(key)
	client, exists := s.clients[shardID]
	if !exists {
		return nil, ErrShardNotFound
	}
	return client.Get(ctx, key)
}

func (s *StoreBox) Del(ctx context.Context, key []byte) error {
	shardID := s.getShardID(key)
	client, exists := s.clients[shardID]
	if !exists {
		return fmt.Errorf("shard %d not found", shardID)
	}
	return client.Del(ctx, key)
}

func (s *StoreBox) Close() error {
	return nil
}
