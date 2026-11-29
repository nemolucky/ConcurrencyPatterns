package domain

import (
	"bufio"
	"context"
	"os"
)

type Component interface {
	GetPath() string
	IsFolder() bool
	CountWord(ctx context.Context) (int, error)
}

type baseComponent struct {
	name     string
	path     string
	isFolder bool
}

func (b *baseComponent) GetName() string {
	return b.name
}

func (b *baseComponent) GetPath() string {
	return b.path
}

func (b *baseComponent) IsFolder() bool {
	return b.isFolder
}

type File struct {
	*baseComponent
}

func NewFile(name, path string) *File {
	return &File{
		baseComponent: &baseComponent{
			name:     name,
			path:     path,
			isFolder: false,
		},
	}
}

func (fl *File) CountWord(ctx context.Context) (int, error) {

	file, err := os.Open(fl.path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	count := 0
	for {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if !scanner.Scan() {
			break
		}
		count++
	}

	if err := scanner.Err(); err != nil {
		return 0, err
	}

	return count, nil
}

type Folder struct {
	*baseComponent
}

func NewFolder(name, path string) *Folder {
	return &Folder{
		baseComponent: &baseComponent{
			name:     name,
			path:     path,
			isFolder: true,
		},
	}
}

func (fd *Folder) CountWord() (int, error) {
	return 0, nil
}
