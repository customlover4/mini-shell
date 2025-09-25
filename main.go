package main

import (
	"bufio"
	"fmt"
	"minishell/commands"
	"os"
	"os/signal"
	"syscall"
)

// поменять чтоб функции возвращали результат в одно места и в этом месте мы уже сами решали
// как его принтить либо забить хуй хз как проснусь подумаю

func main() {
	sc := bufio.NewScanner(os.Stdin)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	fmt.Print("shell> ")

	for sc.Scan() {
		v := sc.Text()

		if len(v) == 0 {
			fmt.Print("shell> ")
			continue
		}

		commands.Handle(v, sig)

		fmt.Print("shell> ")
	}
	if sc.Err() != nil {
		fmt.Println(sc.Err())
	}
}
