package output

import "fmt"

type ContributorsOutput struct {
	Username string `json:"login"`
	Amount int `json:"contributions"`
	StatusCode string `json:"status"`
}


func PrintContributorsInfo(info []ContributorsOutput) {

	fmt.Println()
	for _, infos := range info {
		fmt.Println("[X] Username:", infos.Username)
		fmt.Println("[X] Number of contributions:", infos.Amount)
		fmt.Println()
	}
}