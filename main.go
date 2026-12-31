package main

import (
	"errors"
	"os"

	"github.com/icosillion/hyas/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		var exitErr *cmd.ExitError
		if errors.As(err, &exitErr) {
			if exitErr.Err != nil {
				cmd.Printer().Errorf("%v", exitErr.Err)
			}
			os.Exit(exitErr.Code)
		}
		cmd.Printer().Errorf("%v", err)
		os.Exit(1)
	}
}
