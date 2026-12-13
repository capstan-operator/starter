// The app command runs the operator and its console commands.
package main

import (
	"github.com/capstan-operator/capstan"

	"app/bootstrap"
)

func main() {
	operator.Run(bootstrap.Options())
}
