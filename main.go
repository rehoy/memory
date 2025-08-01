package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

type Person struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Found     bool   `json:"found"`
}

type Persons struct {
	Persons []Person `json:"persons"`
}

func main() {

	list := flag.Bool("list", false, "list all monitored persons")
	add := flag.String("add", "", "add person to monitoring")
	remove := flag.String("remove", "", "remove person from monitoring")
	run := flag.Bool("run", false, "run programme")

	flag.Parse()

	persons, err := loadPersons()
	if err != nil {
		fmt.Println(fmt.Errorf("Could not load persons, won't add or remove person: \v", err))
		return
	}

	if *list {
		listPersons(persons)
	}

	if *add != "" {
		firstName := ""
		lastName := ""
		names := strings.Split(*add, " ")
		firstName = names[0]
		if len(names) == 1 {
			lastName = ""
		} else {
			lastName = names[1]
		}

		person := Person{firstName, lastName, false}
		persons = append(persons, person)

	}

	if *remove != "" {
	}

	err = savePersons(persons)
	if err != nil {
		fmt.Println("Could not save persons", err)
	}

	if *run {

		Run(persons)
	}

}

func savePersons(persons []Person) error {

	p := Persons{persons}
	bytes, err := json.Marshal(&p)
	if err != nil {
		return fmt.Errorf("Could not marshal person list, %v", err)
	}

	file, err := os.OpenFile("persons.json", os.O_WRONLY|os.O_CREATE, 064)
	defer file.Close()
	if err != nil {
		return fmt.Errorf("Could not open file persons.json %v", err)
	}

	_, err = file.Write(bytes)
	if err != nil {
		return fmt.Errorf("Could not write to file persons.json, %v", err)
	}
	fmt.Println("Successfully written to file")

	return nil
}

func listPersons(persons []Person) {

	for _, person := range persons {
		fmt.Printf("%s %s, found: %v\n", person.FirstName, person.LastName, person.Found)
	}

}

func loadPersons() ([]Person, error) {

	file, err := os.Open("persons.json")
	if err != nil {
		return nil, fmt.Errorf("Could not open file persons.json, %v", err)
	}
	defer file.Close()

	bytes, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("Could not read bytes from file persons.json, %v", err)
	}

	var persons Persons

	err = json.Unmarshal(bytes, &persons)
	if err != nil {
		return nil, fmt.Errorf("Could not unmarshal bytes to json, %v", err)
	}

	fmt.Println(persons.Persons)
	fmt.Println(len(persons.Persons))

	return persons.Persons, nil
}

func Run(persons []Person) {

	ticker := time.NewTicker(time.Second * 1)

	for _ = range ticker.C {
		listPersons(persons)
		fmt.Println("")
	}

}
