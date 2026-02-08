package data

import "time"

// Interface for key-value pair storage
type Storage interface {
	Set(key string, value string) error
	Get(key string) (string, bool)
	SetExpiry(key string, expiry time.Time)
	GetExpiry(key string) (time.Time, bool)
	Exists(key string) bool
	Delete(key string)
}
