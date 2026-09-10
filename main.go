package main

import "fmt"

func main(){
	seasons := []int{2021,2022,2023,2024,2025}
	firstSeason := 2023

	for _, season := range seasons {
		if season >= firstSeason{
			showPlayer("Josh Allen", 17, season)
		}
	}
}

func showPlayer(name string, number int, season int){
	heading := playerHeading(name, season)

	fmt.Println(heading)
	fmt.Println("Name: ", name)
	fmt.Println("Number: ", number)
	fmt.Println("Season: ", season)
	fmt.Println("---")
}

func playerHeading(name string, season int) string{
	if season == 0 {
		return fmt.Sprintf("%s | Career", name)
	} else {
		return fmt.Sprintf("%s | Season %d", name, season)
	}
}
