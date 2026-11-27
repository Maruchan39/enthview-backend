package main

import (
	"context"
	"enthview-backend/internal/provider"
	"enthview-backend/pkg/unixhttp"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"time"

	"github.com/cockroachdb/errors"
)

var unixSocket string
var port int
var host string

func main() {
	flags := flag.NewFlagSet("", flag.ExitOnError)
	flags.StringVar(&unixSocket, "unix-socket", "", "web app unix socket")
	flags.IntVar(&port, "port", 1234, "web app port")
	flags.StringVar(&host, "host", "127.0.0.1", "web app host")
	_ = flags.Parse(os.Args[1:])

	app := provider.New()
	app.Provide()

	slog.Info("Starting web app")

	var address string

	if unixSocket != "" {
		listener, err := unixhttp.NewListener(unixSocket)
		if err != nil {
			log.Fatal("Failed to create unix socket listener", "error", err)
		}

		defer listener.Close()

		app.Echo.Listener = listener
		address = ""
		slog.Info("Listening on unix socket", "socket", unixSocket)
	} else {
		address = fmt.Sprintf("%s:%d", host, port)
		slog.Info("Listening on address", "address", address)
	}

	app.PrepareEcho()

	api := app.Echo

	go func() {
		if err := api.Start(address); err != nil {
			slog.Info("Shutting down the server")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := api.Shutdown(ctx); err != nil {
		log.Fatal("Failed to shutdown",
			"error", err,
			"stack", fmt.Sprintf("%+v", errors.WithStack(err)),
		)
	}

}
