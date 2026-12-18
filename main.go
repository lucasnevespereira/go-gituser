// Release builds, Homebrew and the old go install path build from the root. Users should install cmd/gituser.
package main

import (
	"github.com/lucasnevespereira/go-gituser/cmd"
)

func main() {
	cmd.Execute()
}
