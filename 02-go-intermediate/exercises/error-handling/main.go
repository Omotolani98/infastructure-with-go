package main

import (
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

var (
	ErrCouldNotUnmarshal = "could not unmarshal yaml"
)

func main() {
	var p Person
	p.getPerson()

	fmt.Println(p)
}

type Person struct {
	Name string `yaml:"name"`
	Age string `yaml:"age"`
	Address
}

type Address struct {
	Street string `yaml:"street"`
	ZipCode string `yaml:"zipCode"`
	City string `yaml:"city"`
	Country string `yaml:"country"`
}

func (p *Person) getPerson() *Person {
	readPersonFile, err := os.ReadFile("config.yaml")
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("File does not exist")
	}

	err = yaml.Unmarshal(readPersonFile, p)
	pErr := &PersonErr{
		Msg: ErrCouldNotUnmarshal,
	}
	if errors.As(err, pErr) {
		fmt.Printf("%s\n", pErr.Msg)
	}

	return p
}

type PersonErr struct {
	Msg string
}

func (p PersonErr) Error() string {
    return p.Msg
}

