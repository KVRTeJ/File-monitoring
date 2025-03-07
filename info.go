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
	SetPath(string) bool
}

func (f *FileInfo) Path() string { return f.path }
func (f *FileInfo) Size() int64  { return f.size }
func (f *FileInfo) Exists() bool { return f.exists }
func (f *FileInfo) SetPath(p string) bool {
	if f.path == p {
		return false
	}
	f.path = p
	return true
}
func NewInfo(p string, n int64, e bool) *FileInfo { return &FileInfo{p, n, e} }

type Observer struct{ files []FileInfo }
type Watcher interface{ Run() }
