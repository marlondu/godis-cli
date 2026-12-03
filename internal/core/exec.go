package core

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/gomodule/redigo/redis"
)

// Connect runs an interactive Redis session for server until the user exits.
func Connect(server RedisServer, in io.Reader, out io.Writer) error {
	conn, err := dial(server)
	if err != nil {
		return fmt.Errorf("connect to %s: %w", server.Name, err)
	}
	defer conn.Close()

	reader := bufio.NewReader(in)
	for {
		fmt.Fprintf(out, "%s> ", server.Name)
		line, readErr := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "exit" || line == "quit" {
			fmt.Fprintln(out, "exit ...")
			return nil
		}
		if line != "" {
			fields := strings.Fields(line)
			if err := ensureConnected(&conn, server); err != nil {
				fmt.Fprintf(out, "reconnect error: %v\n", err)
			} else if reply, err := conn.Do(fields[0], args(fields[1:])...); err != nil {
				fmt.Fprintf(out, "execute command %s: %v\n", fields[0], err)
			} else {
				printReply(out, reply)
			}
		}
		if errors.Is(readErr, io.EOF) {
			return nil
		}
		if readErr != nil {
			return fmt.Errorf("read input: %w", readErr)
		}
	}
}

func args(fields []string) []any {
	params := make([]any, len(fields))
	for i, f := range fields {
		params[i] = f
	}
	return params
}

func dial(server RedisServer) (redis.Conn, error) {
	options := []redis.DialOption{
		redis.DialKeepAlive(15 * time.Minute),
		redis.DialConnectTimeout(3 * time.Second),
	}
	if password := Decrypt(server.Auth); password != "" {
		options = append(options, redis.DialPassword(password))
	}
	address := net.JoinHostPort(server.Host, strconv.Itoa(server.Port))
	return redis.Dial("tcp", address, options...)
}

// ensureConnected replaces a dead connection with a fresh one.
func ensureConnected(conn *redis.Conn, server RedisServer) error {
	if (*conn).Err() == nil {
		return nil
	}
	replacement, err := dial(server)
	if err != nil {
		return err
	}
	(*conn).Close()
	*conn = replacement
	return nil
}

func printReply(out io.Writer, reply any) {
	switch v := reply.(type) {
	case []byte:
		fmt.Fprintln(out, string(v))
	case string, int, int64, float64, bool:
		fmt.Fprintln(out, v)
	case nil:
		fmt.Fprintln(out)
	case []any:
		for _, item := range v {
			printReply(out, item)
		}
	}
}
