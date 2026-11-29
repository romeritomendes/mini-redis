package store

import (
	"sync"
	"time"
)

type Entity struct {
	mu     sync.RWMutex
	store  map[string]string
	expiry map[string]time.Time
}

func NewEntity() *Entity {
	return &Entity{
		store:  make(map[string]string),
		expiry: make(map[string]time.Time),
	}
}

func (db *Entity) PING() string {
	return "PONG\r\n"
}

func (db *Entity) Set(key, value string) bool {
	db.store[key] = value

	return true
}

func (db *Entity) Get(key string) (string, bool) {
	_, ok := db.store[key]
	if ok {
		return db.store[key], true
	}

	return "", false
}

func (db *Entity) Del(key string) bool {
	_, ok := db.store[key]
	if ok {
		delete(db.store, key)
		return true
	}

	return false
}
