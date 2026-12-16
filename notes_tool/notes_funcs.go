package notes

import (
	"fmt"
	/* "strings" */
)

func show_operations() {
	fmt.Println("Select operation (1/2/3/4):")
	fmt.Print(("1. Show notes.\n2. Add a note.\n3. Delete a note.\n4. Exit.\n\n")) //here inputs for the first user choices
}

func show_notes() { // shows available notes currently
	fmt.Println()
	fmt.Println("Notes:")
	fmt.Print("") //need to figure out how to print notes from database
}

func show_enternote() {
	fmt.Println()
	fmt.Println("Enter the note text:")
	fmt.Print("") // here would be user input?
}

