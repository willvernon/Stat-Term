package main

import (
	"flag"
	"fmt"
	"time"
)

func main() {
	currentYear := time.Now().Year()
	playerPtr := flag.String("name", "Player Name", "NFL Player Name")
	seasonPtr := flag.Int("season", currentYear, "Season Year")
	flag.Parse()

	showPlayer(*playerPtr, *seasonPtr)
}

func showPlayer(player string, season int) {
	heading := playerHeading(player, season)

	fmt.Println(heading)
	fmt.Println("Name: ", player)
	// fmt.Println("Number: ", player.number)
	fmt.Println("Season: ", season)
	fmt.Println("---")
}

func playerHeading(name string, season int) string {
	if season == 0 {
		return fmt.Sprintf("%s | Career", name)
	} else {
		return fmt.Sprintf("%s | Season %d", name, season)
	}
}
