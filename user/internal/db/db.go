// Package db holds global DB access configuration for the user module.
// It is intentionally an internal package so that only packages under
// github.com/jekymicro/jekymicro/user can access it.
package db

import "github.com/jekymicro/jekymicro/user/interfaces"

var (
	client  interfaces.DBClient
	service string
)

// Set configures the DB client and service name used by sessions.
func Set(c interfaces.DBClient, name string) {
	client = c
	service = name
}

// Client returns the configured DB client, or nil if not set.
func Client() interfaces.DBClient { return client }

// Service returns the configured DB service name.
func Service() string { return service }
