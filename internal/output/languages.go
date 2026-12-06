package output

import "fmt"

func PrintLanguagesInfo(info map[string]int) {

	// if statusCode == 404 {
	// 	PrintLanguagesInfoNotFound()
	// 	return
	// }

	fmt.Println()
	for language, amount := range info {
		fmt.Println("[X] Language:", language)
		fmt.Println("[X] Number of bytes:", amount)
		fmt.Println()
	}
}

func PrintLanguagesInfoNotFound() {
	fmt.Println()
	fmt.Println("[X] There is no instance of this repository for this user.")
	fmt.Println()
}
