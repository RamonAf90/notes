package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func welcome() {
	fmt.Println("Welcome to the notes Tool!")
}

func getInput() string {
	if len(os.Args) != 2 {
		fmt.Println("Invalid operation, pls enter database name")
		os.Exit(1)
	}
	return os.Args[1]
}

func readInput(p string) string {
	fmt.Print(p + " ")
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func showNotes(f string) {
	file, err := os.Open(f)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	fmt.Println("\nNotes:")
	scanner := bufio.NewScanner(file)
	index := 1
	for scanner.Scan() {
		fmt.Printf("%03d - %s\n", index, scanner.Text())
		index++
	}
	if index == 1 {
		fmt.Println("no notes found")
	}
}

func addNote(f string) {
	note := readInput("enter the note text:")
	if strings.TrimSpace(note) == "" {
		fmt.Println("Note cannot be empty")
		return
	}

	file , err := os.OpenFile(f, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error opening file for writing:", err)
		return
	}
	defer file.Close()

	_, err = file.WriteString(note + "\n")
	if err != nil {
		fmt.Println("Error writing note to file:", err)
	} else {
		fmt.Println("Note added successfully.")
	}
}

func readNotes(f string) ([]string, error) {
	file, err := os.Open(f)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var notes []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		notes = append(notes, scanner.Text())
	}
	return notes, scanner.Err()
}

func writeNotes(f string, notes []string) error {
	file , err := os.Create(f)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, note := range notes {
		_, err = file.WriteString(note + "\n")
		if err != nil {
			return err
		}
	}
	return nil
}

func deleteNote(f string) {
	notes, err := readNotes(f)
	if err != nil {
		fmt.Println("Error reading notes:", err)
		return
	}

	if len(notes) == 0 {
		fmt.Println("No notes to delete.")
		return
	}

	showNotes(f)
	choice := readInput("Enter the number of note to remove or 0 to cancel:")
	index, err := strconv.Atoi(choice)
	if err != nil || index < 0 || index > len(notes) {
		fmt.Println("Invalid note number.")
		return
	}
	if index == 0 {
		return
	}

	notes = append(notes[:index - 1], notes[index:]...)
	err = writeNotes(f, notes)
	if err != nil {
		fmt.Println("Error updating notes:", err)
	} else {
		fmt.Println("Note deleted successfully.")
	}
}

func main() {

	welcome()
	collection := getInput()
	filePath := collection + ".txt"
// if there isn't file, create it
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		file , err := os.Create(filePath)
		if err != nil {
			fmt.Println("Error creating collection:", err)
			return
		}
		file.Close()
	}

	for {
		fmt.Println("\nSelect operation:")
		fmt.Println("1. Show notes")
		fmt.Println("2. Add a note")
		fmt.Println("3. Delete a note")
		fmt.Println("4. Exit")

		choice := readInput("Enter choice:")

		switch choice {
		case "1":
			showNotes(filePath)
		case "2":
			addNote(filePath)
		case "3":
			deleteNote(filePath)
		case "4":
			fmt.Println("Exiting ...")
			return
		default:
			fmt.Println("Invalid. pls enter 1 or 2 or 3 or 4.")
		}
	}
}