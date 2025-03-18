package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestLifecycle(t *testing.T) {
	p := t.TempDir() + "/sample"
	var s state
	for _, step := range []struct{ data, want string }{{"-", "does not exist"}, {"-", ""}, {"", "exists and it's size is 0"}, {"abc", "changed size to 3"}, {"def", ""}, {"-", "does not exist"}, {"x", "exists and it's size is 1"}} {
		if step.data == "-" {
			if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
		} else if err := os.WriteFile(p, []byte(step.data), 0600); err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		if err := s.check(p, &b); err != nil {
			t.Fatal(err)
		}
		if (step.want == "") != (b.Len() == 0) || !strings.Contains(b.String(), step.want) {
			t.Fatal(b.String(), step.want)
		}
	}
}
