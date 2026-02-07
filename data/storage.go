package data

// Interface for key-value pair storage
type Storage interface {
	Set(key string, value string) error
	Get(key string) (string, bool)
}
