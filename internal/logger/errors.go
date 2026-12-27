package logger

import (
	"fmt"
	"os"

	"github.com/fatih/color"
)

func PrintError(err error) {
	fmt.Fprintf(os.Stderr, color.RedString("error: ")+"%v\n", err)
}

func PrintErrorWithMessage(err error, message string) {
	fmt.Fprintf(os.Stderr, color.RedString("error: ")+" %s - %v \n", message, err)
}
