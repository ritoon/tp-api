package models

// index,budget,genres,homepage,id,keywords,original_language,original_title,overview,popularity,production_companies,production_countries,release_date,revenue,runtime,spoken_languages,status,tagline,title,vote_average,vote_count,cast,crew,director
type Movie struct {
	Index               int      `csv:"index"`
	ID                  int      `csv:"id" gorm:"primaryKey"`
	Title               string   `csv:"title"`
	Genre               []string `csv:"genre" gorm:"serializer:json"` // convert to string array
	Year                int      `csv:"year"`
	Director            string   `csv:"director"`
	Overview            string   `csv:"overview"`
	Popularity          float64  `csv:"popularity"`
	Revenue             float64  `csv:"revenue"`
	Runtime             float64  `csv:"runtime"`
	Status              string   `csv:"status"`
	Tagline             string   `csv:"tagline"`
	VoteAverage         float64  `csv:"vote_average"`
	VoteCount           int      `csv:"vote_count"`
	Cast                []string `csv:"cast" gorm:"serializer:json"`
	Crew                []string `csv:"crew" gorm:"serializer:json"`
	Keywords            []string `csv:"keywords" gorm:"serializer:json"`
	ProductionCompanies []string `csv:"production_companies" gorm:"serializer:json"`
	ProductionCountries []string `csv:"production_countries" gorm:"serializer:json"`
	Homepage            string   `csv:"homepage"`
	OriginalLanguage    string   `csv:"original_language"`
	OriginalTitle       string   `csv:"original_title"`
	ReleaseDate         string   `csv:"release_date"`
	SpokenLanguages     []string `csv:"spoken_languages" gorm:"serializer:json"`
	Budget              float64  `csv:"budget"`
}
