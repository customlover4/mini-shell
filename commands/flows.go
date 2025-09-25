package commands

import "os"

type Flow struct {
	Fl  string
	Idx int
}

func getFlow(args []string) []Flow {
	result := make([]Flow, 0, 2)
	for i, v := range args {
		if v == ">" || v == "<" || v == ">>" || v == "2>" {
			result = append(result, Flow{v, i})
		}
	}

	return result
}

type ProcessFlows struct {
	Fin  *os.File
	Fout *os.File
	Ferr *os.File
}

func parseFlows(args []string) (*ProcessFlows, []string, error) {
	flows := getFlow(args)
	
	pf := &ProcessFlows{}
	var err error
	var flag int
	var nargs []string

	if len(flows) != 0 {
		nargs = make([]string, len(args[:flows[0].Idx]))
		copy(nargs, args[:flows[0].Idx])

		for _, fl := range flows {
			switch fl.Fl {
			case ">", ">>":
				if fl.Fl == ">" {
					flag = os.O_APPEND | os.O_CREATE | os.O_WRONLY
				} else {
					flag = os.O_TRUNC | os.O_CREATE | os.O_WRONLY
				}

				if fl.Idx+1 >= len(args) {
					return pf, nargs, ErrToLittleArguments
				}

				pf.Fout, err = os.OpenFile(args[fl.Idx+1], flag, 0644)
				if err != nil {
					return pf, nargs, err
				}

			case "<":
				if fl.Idx+1 >= len(args) {
					return pf, nargs, ErrToLittleArguments
				}

				pf.Fin, err = os.Open(args[fl.Idx+1])
				if err != nil {
					return pf, nargs, err
				}

			case "2>":
				if fl.Idx+1 >= len(args) {
					return pf, nargs, ErrToLittleArguments
				}

				pf.Ferr, err = os.OpenFile(
					args[fl.Idx+1],
					os.O_APPEND|os.O_CREATE|os.O_WRONLY,
					0644,
				)
				if err != nil {
					return pf, nargs, err
				}

			}
		}
	}

	return pf, nargs, nil
}
