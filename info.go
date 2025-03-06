package main

type FileInfo struct {
	path   string
	size   int64
	exists bool
}
type Info interface {
	Path() string
	Size() int64
	Exists() bool
	SetPath(string)
}

func (f *FileInfo) Path() string     { return f.path }
func (f *FileInfo) Size() int64      { return f.size }
func (f *FileInfo) Exists() bool     { return f.exists }
func (f *FileInfo) SetPath(p string) { f.path = p }
