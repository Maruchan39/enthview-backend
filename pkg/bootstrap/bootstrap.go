package bootstrap

import (
	"fmt"
	"log"
	"os"

	"github.com/cockroachdb/errors"
	"go.uber.org/dig"
)

var Container *dig.Container

func init() {
	Container = dig.New()
}

func Provide(function interface{}, opts ...dig.ProvideOption) {
	err := Container.Provide(function, opts...)
	if err != nil {
		log.Fatal("Failed to execute Provide",
			"error", err,
			"stack", fmt.Sprintf("%+v", errors.WithStack(err)),
		)
	}
}

func Invoke(function interface{}, opts ...dig.InvokeOption) {
	err := Container.Invoke(function, opts...)
	if err != nil {
		log.Fatal("Failed to execute Invoke",
			"error", err,
			"stack", fmt.Sprintf("%+v", errors.WithStack(err)),
		)
	}
}

func Die(message string) {
	fmt.Println(message)
	os.Exit(1)
}
