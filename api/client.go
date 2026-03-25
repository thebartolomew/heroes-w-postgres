package api

import (
	"encoding/json"
	"fmt"
	"justice-league/models"
	"net/http"
)

func GetHero(id string) (*models.Character, error) {
	url := fmt.Sprintf("https://cdn.jsdelivr.net/gh/akabab/superhero-api@0.3.0/api/id/%s.json", id)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("герой с ID %s не найден", id)
	}

	var hero models.Character
	if err := json.NewDecoder(resp.Body).Decode(&hero); err != nil {
		return nil, err
	}
	fmt.Println(&hero)
	return &hero, nil
}

func GetAllHeroes() ([]models.Character, error) {
	url := "https://cdn.jsdelivr.net/gh/akabab/superhero-api@0.3.0/api/all.json"
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var all []models.Character
	if err := json.NewDecoder(resp.Body).Decode(&all); err != nil {
		return nil, err
	}
	return all, nil
}
