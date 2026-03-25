package models

type Character struct {
	Id         int    `json:"id"`
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	Powerstats struct {
		Intelligence int `json:"intelligence"`
		Strength     int `json:"strength"`
		Speed        int `json:"speed"`
		Durability   int `json:"durability"`
		Power        int `json:"power"`
		Combat       int `json:"combat"`
	} `json:"powerstats"`
	Appearance struct {
		Gender    string   `json:"gender"`
		Race      string   `json:"race"`
		Height    []string `json:"height"`
		Weight    []string `json:"weight"`
		EyeColor  string   `json:"eyeColor"`
		HairColor string   `json:"hairColor"`
	}
	Biography struct {
		FullName        string   `json:"fullName"`
		AlterEgos       string   `json:"alterEgos"`
		Aliases         []string `json:"aliases"`
		PlaceOfBirth    string   `json:"placeOfBirth"`
		FirstAppearance string   `json:"firstAppearance"`
		Publisher       string   `json:"publisher"`
		Alignment       string   `json:"alignment"`
	}
	Work struct {
		Occupation string `json:"occupation"`
		Base       string `json:"base"`
	}
	Connections struct {
		GroupAffiliation string `json:"groupAffiliation"`
		Relatives        string `json:"relatives"`
	}
	Images struct {
		Xs string `json:"xs"`
		Sm string `json:"sm"`
		Md string `json:"md"`
		Lg string `json:"lg"`
	} `json:"images"`
}
