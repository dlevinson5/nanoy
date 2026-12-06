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
				fmt.Fprintln(out, "usage: nanoy [options] [file ...]")
				fmt.Fprintln(out, "       nanoy -v            print version")
				fmt.Fprintln(out, "       nanoy -h            print help")
				fmt.Fprintln(out, "In the editor: F1 help, F10 menu, F12 syntax colors (~/.nanoy), Ctrl-O write, Ctrl-X close.")
				return
			case "-v", "--version":
				fmt.Fprintf(out, "nanoy %s (go)\n", ver)
				return
			case "--config":
				if i+1 >= len(args) {
					fmt.Fprintln(os.Stderr, "nanoy: --config requires a file path")
					exitCode = 1
					return
				}
				os.Setenv("NANOY_CONFIG", args[i+1])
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
