// Root entry point. Keeping a one-line main here means both install paths
// produce the same binary:
//
//	go install github.com/ctkqiang/qianliyan@latest
//	go install github.com/ctkqiang/qianliyan/cmd/qianliyan@latest
package main

import "github.com/ctkqiang/qianliyan/internal/app"

func main() {
	app.Run()
}
