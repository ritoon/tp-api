package data

import (
	"strings"
	"testing"
)

const sampleCSV = `index,budget,genres,homepage,id,keywords,original_language,original_title,overview,popularity,production_companies,production_countries,release_date,revenue,runtime,spoken_languages,status,tagline,title,vote_average,vote_count,cast,crew,director
0,237000000,Action Adventure Fantasy Science Fiction,http://www.avatarmovie.com/,19995,culture clash future space war,en,Avatar,"In the 22nd century, a paraplegic Marine...",150.437577,"[{""name"": ""Ingenious Film Partners"", ""id"": 289}, {""name"": ""Dune Entertainment"", ""id"": 444}]","[{""iso_3166_1"": ""US"", ""name"": ""United States of America""}]",2009-12-10,2787965087,162.0,"[{""iso_639_1"": ""en"", ""name"": ""English""}]",Released,Enter the World of Pandora.,Avatar,7.2,11800,Sam Worthington Zoe Saldana,"[{'name': 'Stephen E. Rivkin', 'job': 'Editor'}, {'name': ""Conan O'Brien"", 'job': 'Host'}]",James Cameron
1,0,Drama,,380097,,en,America Is Still the Place,,0.0,[],[],,0,,[],Released,,America Is Still the Place,0.0,0,,[],
2,0,Drama,,pas-un-nombre,,en,Broken,,0.0,[],[],,0,,[],Released,,Broken,0.0,0,,[],
`

func TestParseMovieFromCSV(t *testing.T) {
	movies, err := parseMovieFromCSV(strings.NewReader(sampleCSV))
	if err != nil {
		t.Fatalf("erreur inattendue: %v", err)
	}
	if len(movies) != 2 {
		t.Fatalf("attendu 2 films (la ligne avec un id invalide est ignorée), obtenu %d", len(movies))
	}

	avatar := movies[0]
	if avatar.ID != 19995 || avatar.Title != "Avatar" || avatar.Year != 2009 {
		t.Errorf("Avatar mal parsé: id=%d title=%q year=%d", avatar.ID, avatar.Title, avatar.Year)
	}
	if avatar.Director != "James Cameron" || avatar.Runtime != 162 || avatar.VoteCount != 11800 {
		t.Errorf("champs simples: director=%q runtime=%v votes=%d", avatar.Director, avatar.Runtime, avatar.VoteCount)
	}
	assertEqual(t, "production_companies", avatar.ProductionCompanies, []string{"Ingenious Film Partners", "Dune Entertainment"})
	assertEqual(t, "production_countries", avatar.ProductionCountries, []string{"United States of America"})
	assertEqual(t, "spoken_languages", avatar.SpokenLanguages, []string{"English"})
	assertEqual(t, "crew", avatar.Crew, []string{"Stephen E. Rivkin", "Conan O'Brien"})
	assertEqual(t, "keywords", avatar.Keywords, []string{"culture", "clash", "future", "space", "war"})
	assertEqual(t, "cast", avatar.Cast, []string{"Sam Worthington Zoe Saldana"})

	empty := movies[1]
	if empty.ID != 380097 || empty.Year != 0 || empty.Runtime != 0 {
		t.Errorf("valeurs vides mal tolérées: id=%d year=%d runtime=%v", empty.ID, empty.Year, empty.Runtime)
	}
	if empty.Crew != nil || empty.Cast != nil || empty.ProductionCompanies != nil {
		t.Errorf("listes vides attendues nil: crew=%v cast=%v companies=%v", empty.Crew, empty.Cast, empty.ProductionCompanies)
	}
}

func TestParseMovieFromCSV_MissingColumn(t *testing.T) {
	_, err := parseMovieFromCSV(strings.NewReader("index,budget\n0,1\n"))
	if err == nil {
		t.Fatal("attendu une erreur de colonne manquante")
	}
}

func TestSplitGenres(t *testing.T) {
	cases := map[string][]string{
		"":                     nil,
		"Drama":                {"Drama"},
		"Comedy Drama Romance": {"Comedy", "Drama", "Romance"},
		"Action Adventure Fantasy Science Fiction": {"Action", "Adventure", "Fantasy", "Science Fiction"},
		"TV Movie Drama": {"TV Movie", "Drama"},
	}
	for in, want := range cases {
		assertEqual(t, "splitGenres("+in+")", splitGenres(in), want)
	}
}

func assertEqual(t *testing.T, name string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s: obtenu %v, attendu %v", name, got, want)
		return
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("%s: obtenu %v, attendu %v", name, got, want)
			return
		}
	}
}
