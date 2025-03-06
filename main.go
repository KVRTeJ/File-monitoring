package main

import "fmt"

func main() {
	f := FileInfo{path: "test"}
	fmt.Println(f.Path())
	f.SetPath("test2")
	fmt.Println(f.Path())
}
