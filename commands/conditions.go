package commands

import (
	"os"
)

func isCondition(args []string) bool {
	for _, v := range args {
		if v == "&&" || v == "||" {
			return true
		}
	}
	return false
}

func handleConditions(args []string, sig chan os.Signal) error {
	cmd := [][]string{}
	soloCmd := []string{}
	operators := []string{}

	// parse commands and operators
	// soloCmd - tmp var
	// cmd - [["cd", "path"], ["ps"]]
	// operators - ["&&", "&&", "||"]
	for _, v := range args {
		if v == "&&" || v == "||" {
			cmd = append(cmd, soloCmd)
			operators = append(operators, v)
			soloCmd = []string{}
		} else {
			soloCmd = append(soloCmd, v)
		}
	}
	if len(soloCmd) != 0 {
		cmd = append(cmd, soloCmd)
	}

	// if operators more than commands
	if len(cmd) < 2 || len(operators) != len(cmd)-1 {
		return ErrWrongCondition
	}

	// map with operations results
	results := make(map[int]bool)

	for i, v := range operators {
		// get left and right commands from operator
		leftCmd := cmd[i]
		if i+1 >= len(cmd) {
			return ErrWrongCondition
		}
		rightCmd := cmd[i+1]

		// check if we have result of left operation in our map
		var leftResult bool
		var leftAlreadyRun bool
		leftResult, leftAlreadyRun = results[i]

		// check if we have result of right operation in our map
		var rightResult bool
		var rightAlreadyRun bool
		rightResult, rightAlreadyRun = results[i+1]

		// if left operation not runned before
		if !leftAlreadyRun {
			var err error
			if isPipeline(leftCmd) {
				err = handlePipeline(leftCmd, sig)
			} else {
				err = handleCommand(
					os.Stdin, os.Stdout, os.Stderr, leftCmd, sig,
				)
			}
			if err != nil {
				leftResult = false
			} else {
				leftResult = true
			}
		}

		if v == "&&" {
			// if left command not ok and we have &&
			// we will set both operations to false and continue
			// if left command ok we should run right
			if !leftResult {
				results[i] = false
				results[i+1] = false
				continue
			}
		} else {
			// if left command ok and we have ||
			// we will set both to true and continue
			// if left command not ok we should run right
			if leftResult {
				results[i] = true
				results[i+1] = true
				continue
			}
		}

		// same check for right command
		if !rightAlreadyRun {
			var err error
			if isPipeline(rightCmd) {
				err = handlePipeline(rightCmd, sig)
			} else {
				err = handleCommand(
					os.Stdin, os.Stdout, os.Stderr, rightCmd, sig,
				)
			}
			if err != nil {
				rightResult = false
			} else {
				rightResult = true
			}
		}

		if v == "&&" {
			// if left ok and right not we set both to false and continue
			// if both is ok we set true in the end
			if !rightResult {
				results[i] = false
				results[i+1] = false
				continue
			}
		} else {
			// if left not ok and right ok we set true to both
			// if left not ok and right not ok we set false in the end
			if rightResult {
				results[i] = true
				results[i+1] = true
				continue
			}
		}

		if v == "&&" {
			results[i] = true
			results[i+1] = true
		} else {
			results[i] = false
			results[i+1] = false
		}
	}

	return nil
}
