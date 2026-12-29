package controller

import (
	"fmt"
	"io/ioutil"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const autosaveFile = "latest_autosave.mdvl"

type SavedGame struct {
	File    string
	Time    time.Time
	Example bool
}

// Name returns the name of the game without the extension.
func (g SavedGame) Name() string {
	return strings.TrimSuffix(g.File, filepath.Ext(g.File))
}

// SavedGames lists the games of the player starting with the latest, then the examples.
func SavedGames() []SavedGame {
	files, err := ioutil.ReadDir(filepath.FromSlash("saved/"))
	if err != nil {
		fmt.Println(err)
	}
	var games []SavedGame
	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".mdvl" && file.Name() != ".mdvl" {
			games = append(games, SavedGame{File: file.Name(), Time: file.ModTime(), Example: strings.HasPrefix(file.Name(), "example")})
		}
	}
	sort.SliceStable(games, func(i, j int) bool {
		if games[i].Example || games[j].Example {
			return !games[i].Example && games[j].Example
		}
		return games[i].Time.After(games[j].Time)
	})
	return games
}

func GetLatestFile() string {
	files, err := ioutil.ReadDir(filepath.FromSlash("saved/"))
	if err != nil {
		fmt.Println(err)
	}
	var latestModTime time.Time
	var latestFile string
	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".mdvl" && file.ModTime().After(latestModTime) {
			latestModTime = file.ModTime()
			latestFile = file.Name()
		}
	}
	return latestFile
}
