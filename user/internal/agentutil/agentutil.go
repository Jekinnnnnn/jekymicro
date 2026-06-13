// Package agentutil provides common helpers for modules under the user/ tree.
//
// It intentionally does not import business modules, so business modules can
// safely import it without creating circular dependencies.
package agentutil

import (
	"github.com/jekymicro/jekymicro/user/interfaces"
	"github.com/jekymicro/jekymicro/user/session"
)

// AsDefaultSession returns the concrete *DefaultSession when the Session is one.
// This is the escape hatch for internal modules that truly need the
// implementation pointer.
func AsDefaultSession(a interfaces.Session) (*session.DefaultSession, bool) {
	ds, ok := a.(*session.DefaultSession)
	return ds, ok
}

// GetString returns the string value stored under key, or the empty string
// if the key is missing or not a string.
func GetString(a interfaces.Session, key string) string {
	v, _ := a.GetData(key).(string)
	return v
}

// SetString stores a string value under key.
func SetString(a interfaces.Session, key, val string) {
	a.SetData(key, val)
}

// GetInt returns the int value stored under key, or 0 if missing / wrong type.
func GetInt(a interfaces.Session, key string) int {
	v, _ := a.GetData(key).(int)
	return v
}

// SetInt stores an int value under key.
func SetInt(a interfaces.Session, key string, val int) {
	a.SetData(key, val)
}

// GetBytes returns the []byte value stored under key, or nil if missing /
// wrong type.
func GetBytes(a interfaces.Session, key string) []byte {
	v, _ := a.GetData(key).([]byte)
	return v
}

// SetBytes stores a []byte value under key.
func SetBytes(a interfaces.Session, key string, val []byte) {
	a.SetData(key, val)
}

// GetBool returns the bool value stored under key, or false if missing /
// wrong type.
func GetBool(a interfaces.Session, key string) bool {
	v, _ := a.GetData(key).(bool)
	return v
}

// SetBool stores a bool value under key.
func SetBool(a interfaces.Session, key string, val bool) {
	a.SetData(key, val)
}
