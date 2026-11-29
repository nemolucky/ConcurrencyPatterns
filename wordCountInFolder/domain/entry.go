package domain

type Entry struct {
	path  string
	count int
}

func NewEntry(path string, count int) *Entry {
	return &Entry{path: path, count: count}
}

func (e *Entry) GetPath() string {
	return e.path
}

func (e *Entry) GetCount() int {
	return e.count
}
