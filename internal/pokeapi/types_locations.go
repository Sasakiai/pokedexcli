package pokeapi

type NamedResource struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LocationAreaBatch struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Count    int     `json:"count"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type LocationAreaDetails struct {
	ID                   int                    `json:"id"`
	Name                 string                 `json:"name"`
	GameIndex            int                    `json:"game_index"`
	EncounterMethodRates []EncounterMethodRates `json:"encounter_method_rates"`
	Location             NamedResource          `json:"location"`
	Names                []struct {
		Name     string        `json:"name"`
		Language NamedResource `json:"language"`
	} `json:"names"`
	PokemonEncounters []PokemonEncounters `json:"pokemon_encounters"`
}

type EncounterMethodRates struct {
	EncounterMethod NamedResource                   `json:"encounter_method"`
	VersionDetails  []EncounterMethodVersionDetails `json:"version_details"`
}

type EncounterMethodVersionDetails struct {
	Rate    int           `json:"rate"`
	Version NamedResource `json:"version"`
}

type PokemonEncounters struct {
	Pokemon        NamedResource `json:"pokemon"`
	VersionDetails []struct {
		Version          NamedResource `json:"version"`
		MaxChance        int           `json:"max_chance"`
		EncounterDetails []struct {
			MinLevel        int           `json:"min_level"`
			MaxLevel        int           `json:"max_level"`
			ConditionValues []interface{} `json:"condition_values"`
			Chance          int           `json:"chance"`
			Method          NamedResource `json:"method"`
		} `json:"encounter_details"`
	} `json:"version_details"`
}

type PokemonVersionDetails struct {
	Version          NamedResource             `json:"version"`
	MaxChance        int                       `json:"max_chance"`
	EncounterDetails []PokemonEncounterDetails `json:"encounter_details"`
}

type PokemonEncounterDetails struct {
	MinLevel        int           `json:"min_level"`
	MaxLevel        int           `json:"max_level"`
	ConditionValues []interface{} `json:"condition_values"`
	Chance          int           `json:"chance"`
	Method          NamedResource `json:"method"`
}
