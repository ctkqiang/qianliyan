// qianliyan is the command-line entry point. Registration and startup live in
// internal/app so the root package and this package cannot drift apart.
package main

import (
	"github.com/ctkqiang/qianliyan/internal/app"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

func main() {
	utilities.ClearScreen()
	app.Run()
}
