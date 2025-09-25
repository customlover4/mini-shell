package commands

import (
	"os"
	"strings"
	"unicode"
)

func setVarsValuesIntoString(toOut []string) {
	for i, v := range toOut {
		idx := strings.Index(v, "$")
		if idx == -1 {
			continue
		} else if idx == 0 {
			toOut[i] = os.Getenv(v[1:])
		} else if idx > 0 {
			if rune(v[idx-1]) == '\\' {

				toOut[i] = v[:idx-1] + v[idx+1:]

			} else {
				varName := ""
				endVar := 0
				for j := idx + 1; j < len(v) && unicode.IsLetter(rune(v[j])); j++ {
					varName += string(v[j])
					endVar = j
				}

				value := os.Getenv(varName)
				toOut[i] = toOut[i][:idx] + value + toOut[i][endVar+1:]
			}
		}
	}
}
