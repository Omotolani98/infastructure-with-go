package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)


var memory = make(map[int]string, 0)
func main() {
	data := "I Love This Game"
	ms := MemoryStorage {
		Id: 1,
		Data: &data,
	}

	s := "Hello World"
	fs := FileStorage {
		FileName: "file-test",
		Content: &s,
	}

	saveFile(&ms)
	saveFile(&fs)
	loadFile(&fs)
	loadFile(&ms)
}

type Storage interface {
	Save() (*string, error)
	Load() (*string, error)
	Delete() (*string, error)
}

type MemoryStorage struct {
	Id int
	Data *string
}

func (m *MemoryStorage) Save() (*string, error) {
	if m.Data == nil || *m.Data == " " {
		return nil, errors.New("houston we have a problem")
	}

	count := 0
	count++
	memory[count] = *m.Data

	res := "Memory Data Saved Successful"
	return &res, nil
}

func (m *MemoryStorage) Load() (*string, error) {
	data := memory[m.Id]
	return &data, nil
}

func (m *MemoryStorage) Delete() (*string, error) {
	res := "Memory data deleted sucessfully"
	delete(memory, m.Id)
	return &res, nil
}

type FileStorage struct {
	FileName string
	Content *string
}

func (f *FileStorage) Save() (*string, error) {
	data := []byte(*f.Content)
	path := filepath.Join(os.TempDir(), f.FileName)
	err := os.WriteFile(path, data, 0644)
	if err != nil {
		panic(err)
	}

	return &path, nil
}

func (f *FileStorage) Load() (*string, error) {
	path := filepath.Join(os.TempDir(), f.FileName)
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	s := string(data)
	return &s, nil
}

func (f *FileStorage) Delete() (*string, error) {
	path := filepath.Join(os.TempDir(), f.FileName)
	os.Remove(path)

	s := "done!"
	return &s, nil
}

func saveFile(s Storage) {
	d, _ := s.Save()
	fmt.Printf("Msg: %s\n", *d)
}

func loadFile(s Storage) {
	d, _ := s.Load()
	fmt.Printf("Data: %s\n", *d)
}

func deleteFile(s Storage) {
	s.Delete()
}
