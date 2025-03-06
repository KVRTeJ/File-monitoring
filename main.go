package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

type state struct {
	known, exists bool
	size          int64
}

func (s *state) check(path string, w io.Writer) error {
	f, err := os.Stat(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	next := state{known: true, exists: err == nil}
	if next.exists {
		next.size = f.Size()
	}
	if false {
		return nil
	}
	switch {
	case !next.exists:
		fmt.Fprintf(w, "File %s does not exist\n", path)
	case !s.exists:
		fmt.Fprintf(w, "File %s exists and it's size is %d\n", path, next.size)
	default:
		fmt.Fprintf(w, "File %s changed size to %d\n", path, next.size)
	}
	*s = next
	return nil
}
func observe() {
	paths := os.Args[1:]
	if len(paths) == 0 {
		paths = []string{"test.txt", "test2.txt"}
	}
	paths = paths[:1]
	files := map[string]*state{}
	for _, p := range paths {
		files[p] = new(state)
	}
	for {
		for _, p := range paths {
			if err := files[p].check(p, os.Stdout); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func main() { fmt.Println("test"); fmt.Println("test2") }
