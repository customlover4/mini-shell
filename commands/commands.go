package commands

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

var (
	ErrToManyArguments         = errors.New("to many arguments")
	ErrToLittleArguments       = errors.New("to little arguments")
	ErrInternalCommandNotFound = errors.New("internal command not found")

	ErrWrongCondition = errors.New("wrong condition")

	ErrProcessNotFound = errors.New("process not found")
)

func Handle(v string, sig chan os.Signal) {
	args := strings.Fields(v)

	if isCondition(args) {
		err := handleConditions(args, sig)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	} else if isPipeline(args) {
		err := handlePipeline(args, sig)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	} else {
		err := handleCommand(os.Stdin, os.Stdout, os.Stderr, args, sig)
		if errors.Is(err, ErrInternalCommandNotFound) {
			fmt.Println("not found command")
		} else if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}
