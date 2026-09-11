package main

import (
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"time"

	_ "github.com/duckdb/duckdb-go/v2"
)

type PlayerSeasonStats struct {
	Name         string
	Season       int
	Number       int
	PassingYards int
}

func main() {
	// 1. Read user's request
	currentYear := time.Now().Year()

	playerPtr := flag.String("name", "Player Name", "NFL Player Name")
	seasonPtr := flag.Int("season", currentYear, "Season Year")

	flag.Parse()

	// First database query only handles individual seasons.
	if *seasonPtr == 0 {
		fmt.Println("Career totals are not connected yet. Choose a season.")
		return
	}

	// 2. Open the database.
	db, err := sql.Open("duckdb", "")
	if err != nil {
		fmt.Println("Could not open database:", err)
		return
	}
	defer db.Close()

	// 3. Find the player's season stats.
	stats, err := getPlayerStats(db, *playerPtr, *seasonPtr)

	if errors.Is(err, sql.ErrNoRows) {
		fmt.Println("No stats found for that player and season.")
		return
	}

	if err != nil {
		fmt.Println("Could not retrieve stats:", err)
		return
	}

	// 4. Display the result
	showPlayer(stats)

}

func getPlayerStats(
	db *sql.DB,
	name string,
	season int,
) (PlayerSeasonStats, error) {
	var stats PlayerSeasonStats

	err := db.QueryRow(
		`SELECT name, season, number, passing_yards
			From player_stats
			where name = ? AND season = ?`,
		name,
		season,
	).Scan(
		&stats.Name,
		&stats.Season,
		&stats.Number,
		&stats.PassingYards,
	)
	return stats, err
}

func showPlayer(player PlayerSeasonStats) {
	heading := playerHeading(player.Name, player.Season)

	fmt.Println(heading)
	fmt.Println("Name:", player.Name)
	fmt.Println("Number:", player.Number)
	fmt.Println("Season:", player.Season)
	fmt.Println("Passing yards:", player.PassingYards)
	fmt.Println("---")
}

func playerHeading(name string, season int) string {
	if season == 0 {
		return fmt.Sprintf("%s | Career", name)
	}

	return fmt.Sprintf("%s | Season %d", name, season)
}
