package main

import (
	"fmt"
	"os"
)

type exitErr int

func runCLI(args []string) int {
	defer func() {
		tty(false)
	}()
	var exitCode int
	func() {
		defer func() {
			if x := recover(); x != nil {
				if c, ok := x.(exitErr); ok {
					exitCode = int(c)
					return
				}
				panic(x)
			}
		}()

		var files []string
		for i := 0; i < len(args); i++ {
			a := args[i]
			switch a {
			case "-h", "--help":
				_, _ = fmt.Fprintln(out, "usage: nanoy [options] [file ...]")
				_, _ = fmt.Fprintln(out, "       nanoy -v            print version")
				_, _ = fmt.Fprintln(out, "       nanoy -h            print help")
				_, _ = fmt.Fprintln(out, "In the editor: F1 help, F10 menu, F12 syntax colors (~/.nanoy), Ctrl-S save, Ctrl-W close.")
				return
			case "-v", "--version":
				_, _ = fmt.Fprintf(out, "nanoy %s (go)\n", ver)
				return
			case "--config":
				if i+1 >= len(args) {
					_, _ = fmt.Fprintln(os.Stderr, "nanoy: --config requires a file path")
					exitCode = 1
					return
				}
				if err := os.Setenv("NANOY_CONFIG", args[i+1]); err != nil {
					_, _ = fmt.Fprintf(os.Stderr, "nanoy: invalid --config path: %v\n", err)
					exitCode = 1
					return
				}
				i++
			default:
				files = append(files, a)
			}
		}

		loaded, err := loadConfig()
		cfg = loaded
		if err != nil {
			say(fmt.Sprintf("Config warning (%s): %v", configPath(), err))
		}

		runEventLoop(files)
	}()
	return exitCode
}

func main() {
	os.Exit(runCLI(os.Args[1:]))
}
