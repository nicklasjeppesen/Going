// Package contracts holds the interfaces the container hands out for things
// that come from outside the app (a logger, a file storage, a mailer). Models
// and controllers ask for these, never for the implementation in
// infrastructure.
package contracts

// Logger writes a line to the app's log.
type Logger interface {
	Log(message string)
}
