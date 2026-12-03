package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/marlondu/godis-cli/internal/core"
)

const helpText = `this is a command tool for redis

Usage:
   godis-cli [arguments] <command>

The commands are:
   add(a)    add a new redis server
   list(l)   list all servers
   update(u) update a server
   remove(r) remove a server
   conn(c)   connect to a server
   info(i)   show a saved server's configuration

Use "godis-cli help <command>" for more information about a command`

const cmdHelpText = `the supported commands are list(l), add(a), update(u), remove(r), conn(c), info(i)

Usage:
   godis-cli [parameters] <command>

Params:
   -n server's name
   -h server's host
   -p server's port
   -a server's password

Examples:
   godis-cli list
   godis-cli -n local-redis conn
   godis-cli -n prod-redis -h 172.43.10.5 -a 'secret' add`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "godis-cli:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("godis-cli", flag.ContinueOnError)
	fs.SetOutput(out)
	host := fs.String("h", "", "the server host of redis")
	port := fs.Int("p", 6379, "redis server's port")
	auth := fs.String("a", "", "the auth of redis server")
	name := fs.String("n", "", "the name of redis server")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	cmds := fs.Args()
	if len(cmds) == 0 {
		fmt.Fprintln(out, `Use command "godis-cli help" for more information`)
		return nil
	}

	cmd := strings.ToLower(cmds[0])
	if cmd == "help" || cmd == "h" {
		if len(cmds) > 1 {
			printCmdHelp(out, strings.ToLower(cmds[1]))
		} else {
			fmt.Fprintln(out, helpText)
		}
		return nil
	}

	store, err := core.NewStore()
	if err != nil {
		return err
	}
	switch cmd {
	case "list", "l":
		return store.List(out)
	case "add", "a":
		return store.Add(*name, *host, *port, *auth)
	case "update", "u":
		p := *port
		if !flagSet(fs, "p") {
			p = core.KeepPort
		}
		return store.Update(*name, *host, p, *auth)
	case "remove", "r":
		return store.Remove(*name, *host)
	case "conn", "c":
		srv, err := store.Find(*name)
		if err != nil {
			return err
		}
		return core.Connect(srv, os.Stdin, out)
	case "info", "i":
		return store.Info(*name, out)
	default:
		return fmt.Errorf("unknown command %q; use \"godis-cli help\"", cmds[0])
	}
}

func flagSet(fs *flag.FlagSet, name string) bool {
	set := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})
	return set
}

func printCmdHelp(out io.Writer, topic string) {
	switch topic {
	case "help", "h":
		fmt.Fprintln(out, helpText)
	case "list", "l", "add", "a", "update", "u", "remove", "r", "conn", "c", "info", "i":
		fmt.Fprintln(out, cmdHelpText)
	default:
		fmt.Fprintf(out, "unknown help topic %q\n%s\n", topic, helpText)
	}
}
