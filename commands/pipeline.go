package commands

import (
	"bytes"
	"fmt"
	"os"
)

func handlePipeline(args []string, sig chan os.Signal) error {
	inBuf := new(bytes.Buffer)
	outBuf := new(bytes.Buffer)
	errOutBuf := new(bytes.Buffer)

	prevCounter := 0
	for i, s := range args {
		if s == "|" || i == len(args)-1 {

			parseTo := 0
			if s == "|" {
				parseTo = i
			} else {
				parseTo = i + 1
			}

			err := handleCommand(
				inBuf, outBuf, errOutBuf, args[prevCounter:parseTo], sig,
			)
			if err != nil {
				return err
			}

			inBuf = outBuf
			outBuf = new(bytes.Buffer)

			prevCounter = i + 1
		}
	}

	if inBuf.Len() != 0 {
		fmt.Print(inBuf.String())
	}

	return nil
}

func isPipeline(args []string) bool {
	for _, v := range args {
		if v == "|" {
			return true
		}
	}

	return false
}
