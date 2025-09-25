package commands

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/shirou/gopsutil/v3/process"
)

func handleCommand(in io.Reader, out io.Writer, errOut io.Writer, args []string, sig chan os.Signal) error {
	var pf *ProcessFlows
	var err error
	pf, args, err = parseFlows(args)
	if err != nil {
		return err
	}
	defer func() {
		err := pf.Fin.Close()
		if err != nil {
			fmt.Fprintln(errOut, err.Error())
		}
		err = pf.Fout.Close()
		if err != nil {
			fmt.Fprintln(errOut, err.Error())
		}
		err = pf.Ferr.Close()
		if err != nil {
			fmt.Fprintln(errOut, err.Error())
		}
	}()

	if pf.Fin != nil {
		in = pf.Fin
	}
	if pf.Fout != nil {
		out = pf.Fout
	}
	if pf.Ferr != nil {
		errOut = pf.Ferr
	}

	switch args[0] {
	case "cd":
		if len(args) < 2 {
			return ErrToLittleArguments
		} else if len(args) > 2 {
			return ErrToManyArguments
		}
		handleCD(errOut, args[1])

	case "pwd":
		if len(args) > 1 {
			return ErrToManyArguments
		}
		handlePWD(out, errOut)

	case "echo":
		if len(args) < 2 {
			return ErrToLittleArguments
		}
		handleECHO(out, errOut, args[1:])

	case "ps":
		if len(args) > 1 {
			return ErrToManyArguments
		}

		handlePS(out, errOut)

	case "kill":
		if len(args) < 2 {
			return ErrToLittleArguments
		}

		handleKILL(errOut, args[1])

	case "exec":
		if len(args) < 2 {
			return ErrToLittleArguments
		}

		err := handleExternalCommands(in, out, errOut, args[1:], sig)
		if err != nil {
			return err
		}

		return nil

	default:
		return ErrInternalCommandNotFound

	}

	return nil
}

func handleExternalCommands(in io.Reader, out io.Writer, errOut io.Writer, args []string, sig chan os.Signal) error {
	if len(args) == 0 {
		return nil
	}

	ctx, finish := context.WithCancel(context.Background())
	defer finish()

	var e *exec.Cmd

	if len(args) >= 2 {
		e = exec.CommandContext(ctx, args[0], args[1:]...)
	} else {
		e = exec.CommandContext(ctx, args[0])
	}

	e.Stdin = in
	e.Stdout = out
	e.Stderr = errOut

	go func() {
		for range sig {
			finish()
			break
		}
	}()

	return e.Run()
}

func handleCD(errOut io.Writer, path string) {
	err := os.Chdir(path)
	if err != nil {
		fmt.Fprintln(errOut, err)
	}
}

func handlePWD(out io.Writer, errOut io.Writer) {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(errOut, err)
		return
	}
	fmt.Fprintln(out, dir)
}

func handlePS(out io.Writer, errOut io.Writer) {
	processes, err := process.Processes()
	if err != nil {
		fmt.Fprintln(errOut, err)
		return
	}
	fmt.Fprintf(out, "%-8s %s\n", "PID", "NAME")
	for _, p := range processes {
		name, _ := p.Name()
		fmt.Fprintf(out, "%-8d %s\n", p.Pid, name)
	}
}

func handleECHO(out io.Writer, errOut io.Writer, toOut []string) {
	var err error

	setVarsValuesIntoString(toOut)

	toEcho := strings.Join(toOut, " ")
	if rune(toEcho[0]) != '"' || rune(toEcho[len(toEcho)-1]) != '"' {
		toEcho = "\"" + toEcho + "\""
	}

	toEcho, err = strconv.Unquote(toEcho)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return
	}

	fmt.Fprintln(out, toEcho)
}

func handleKILL(errOut io.Writer, pidStr string) {
	tmp, err := strconv.ParseInt(pidStr, 10, 32)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return
	}
	pid := int32(tmp)
	ok, err := process.PidExists(pid)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return
	}
	if !ok {
		fmt.Fprintln(errOut, ErrProcessNotFound)
		return
	}

	processes, err := process.Processes()
	if err != nil {
		fmt.Fprintln(errOut, err)
		return
	}

	var proc *process.Process

	for _, v := range processes {
		if v.Pid == pid {
			proc = v
			break
		}
	}

	err = proc.Terminate()
	if err != nil {
		fmt.Fprintln(errOut, err)
	}
}
