package notes

import "fmt"

func NotesTool() {

	fmt.Println("\nWelcome to the notes tool!\n")
	fmt.Println()

	choice := ""

	for {
		show_operations()
		choice = getInput("Select operation ", []string{"1", "2", "3", "4"})
		
		switch choice {
		case "1" :
			//
		
		case "2" :
			//

		case "3" :
			//

		case "4" : 
			//
		}

		
}