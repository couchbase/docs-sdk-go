package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/couchbase/gocb/v2"
)

// #tag::loggerwrapper[]
// The slog package has no level below Debug, so define one for the more detailed gocb levels.
const levelTrace = slog.LevelDebug - 4

type MySlogLogger struct {
	logger *slog.Logger
}

// Log implements the gocb.Logger interface.
func (l *MySlogLogger) Log(level gocb.LogLevel, offset int, format string, v ...interface{}) error {
	// Convert the gocb level to a slog level.
	var slogLevel slog.Level
	switch level {
	case gocb.LogError:
		slogLevel = slog.LevelError
	case gocb.LogWarn:
		slogLevel = slog.LevelWarn
	case gocb.LogInfo:
		slogLevel = slog.LevelInfo
	case gocb.LogDebug:
		slogLevel = slog.LevelDebug
	default:
		// LogTrace, LogSched, and LogMaxVerbosity
		slogLevel = levelTrace
	}

	// Skip the formatting work for messages that slog would discard.
	ctx := context.Background()
	if !l.logger.Enabled(ctx, slogLevel) {
		return nil
	}

	l.logger.Log(ctx, slogLevel, fmt.Sprintf(format, v...))
	return nil
}

// #end::loggerwrapper[]

func Example_customLogging() {
	// #tag::creation[]
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	gocb.SetLogger(&MySlogLogger{
		logger: logger,
	})
	// #end::creation[]

	opts := gocb.ClusterOptions{
		Authenticator: gocb.PasswordAuthenticator{
			Username: "Administrator",
			Password: "password",
		},
	}

	cluster, err := gocb.Connect("couchbase://localhost", opts)
	if err != nil {
		panic(err)
	}

	bucket := cluster.Bucket("travel-sample")
	collection := bucket.Scope("inventory").Collection("airport")

	err = bucket.WaitUntilReady(5*time.Second, nil)
	if err != nil {
		panic(err)
	}

	_, err = collection.Upsert("mylogger", "logs", nil)
	if err != nil {
		panic(err)
	}

	err = cluster.Close(nil)
	if err != nil {
		panic(err)
	}
}
