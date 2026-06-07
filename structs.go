package main

type PokeApiResponseLocAr struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []LocationArea `json:"results"`
}

type LocationArea struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type PokeApiResponseArea struct {
	Encounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pkmon Pokemon `json:"Pokemon"`
}

type Pokemon struct {
	ID      int           `json:"id"`
	Name    string        `json:"name"`
	BaseExp int           `json:"base_experience"`
	Height  int           `json:"height"`
	Weight  int           `json:"weight"`
	Stats   []PokemonStat `json:"stats"`
	Types   []PokemonType `json:"types"`
}

type PokemonStat struct {
	St       Stat `json:"stat"`
	Effort   int  `json:"effort"`
	BaseStat int  `json:"base_stat"`
}

type Stat struct {
	Name string `json:"name"`
}

type PokemonType struct {
	Slot int  `json:"slot"`
	Tp   Type `json:"type"`
}

type Type struct {
	Name string `json:"name"`
}
