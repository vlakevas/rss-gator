package main

import (
	"errors"
	"fmt"

	"github.com/lib/pq"
)

// usageError returns a uniform "usage: gator <command> <args>" error.
// Pass args as "" for commands that take no arguments.
func usageError(cmd command, args string) error {
	if args == "" {
		return fmt.Errorf("usage: gator %s", cmd.Name)
	}
	return fmt.Errorf("usage: gator %s %s", cmd.Name, args)
}

// isUniqueViolation reports whether err is a Postgres unique constraint violation.
func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code.Name() == "unique_violation"
}
