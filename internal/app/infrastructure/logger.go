// Package infrastructure is the outside world (disk, mail, outside APIs and any
// raw SQL), behind the interfaces in contracts.
package infrastructure

import (
	"log"

	"myapp/internal/app/contracts"
)

// The container hands StdLogger out as a contracts.Logger.
var _ contracts.Logger = (*StdLogger)(nil)

// StdLogger logs with the standard library's log package.
type StdLogger struct{}

// Log writes message as one line.
func (logger *StdLogger) Log(message string) {
	log.Println(message)
}
