package pokeapi

type Pokemon struct {
	ID                     int                  `json:"id"`
	Name                   string               `json:"name"`
	BaseExperience         int                  `json:"base_experience"`
	Height                 int                  `json:"height"`
	IsDefault              bool                 `json:"is_default"`
	Order                  int                  `json:"order"`
	Weight                 int                  `json:"weight"`
	Abilities              []PokemonAbility     `json:"abilities"`
	Forms                  []NamedResource      `json:"forms"`
	GameIndices            []PokemonGameIndex   `json:"game_indices"`
	HeldItems              []PokemonHeldItem    `json:"held_items"`
	LocationAreaEncounters string               `json:"location_area_encounters"`
	Moves                  []PokemonMove        `json:"moves"`
	Species                NamedResource        `json:"species"`
	Sprites                PokemonSprites       `json:"sprites"`
	Cries                  PokemonCries         `json:"cries"`
	Stats                  []PokemonStat        `json:"stats"`
	Types                  []PokemonType        `json:"types"`
	PastTypes              []PokemonTypePast    `json:"past_types"`
	PastAbilities          []PokemonAbilityPast `json:"past_abilities"`
}

type PokemonAbility struct {
	Ability  NamedResource `json:"ability"`
	IsHidden bool          `json:"is_hidden"`
	Slot     int           `json:"slot"`
}

type PokemonGameIndex struct {
	GameIndex int           `json:"game_index"`
	Version   NamedResource `json:"version"`
}

type PokemonHeldItem struct {
	Item           NamedResource                    `json:"item"`
	VersionDetails []PokemonHeldItemsVersionDetails `json:"version_details"`
}

type PokemonHeldItemsVersionDetails struct {
	Rarity  int           `json:"rarity"`
	Version NamedResource `json:"version"`
}

type PokemonMove struct {
	Move                NamedResource                    `json:"move"`
	VersionGroupDetails []PokemonMoveVersionGroupDetails `json:"version_group_details"`
}

type PokemonMoveVersionGroupDetails struct {
	LevelLearnedAt  int           `json:"level_learned_at"`
	VersionGroup    NamedResource `json:"version_group"`
	MoveLearnMethod NamedResource `json:"move_learn_method"`
	Order           int           `json:"order"`
}

type PokemonSprites struct {
	BackDefault      string  `json:"back_default"`
	BackFemale       *string `json:"back_female"`
	BackShiny        string  `json:"back_shiny"`
	BackShinyFemale  *string `json:"back_shiny_female"`
	FrontDefault     string  `json:"front_default"`
	FrontFemale      *string `json:"front_female"`
	FrontShiny       string  `json:"front_shiny"`
	FrontShinyFemale *string `json:"front_shiny_female"`
}

type PokemonCries struct {
	Latest string `json:"latest"`
	Legacy string `json:"legacy"`
}

type PokemonStat struct {
	BaseStat int           `json:"base_stat"`
	Effort   int           `json:"effort"`
	Stat     NamedResource `json:"stat"`
}

type PokemonType struct {
	Slot int           `json:"slot"`
	Type NamedResource `json:"type"`
}

type PokemonTypePast struct {
	Generation NamedResource `json:"generation"`
	Types      []PokemonType `json:"types"`
}

type PokemonAbilityPast struct {
	Generation NamedResource    `json:"generation"`
	Abilities  []PokemonAbility `json:"abilities"`
}
