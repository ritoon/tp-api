package data

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"log/slog"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ritoon/tp-api/models"
)

// Colonnes attendues dans le CSV. On les référence par nom plutôt que par
// position : si l'ordre des colonnes change, le parseur continue de marcher.
const (
	colIndex               = "index"
	colBudget              = "budget"
	colGenres              = "genres"
	colHomepage            = "homepage"
	colID                  = "id"
	colKeywords            = "keywords"
	colOriginalLanguage    = "original_language"
	colOriginalTitle       = "original_title"
	colOverview            = "overview"
	colPopularity          = "popularity"
	colProductionCompanies = "production_companies"
	colProductionCountries = "production_countries"
	colReleaseDate         = "release_date"
	colRevenue             = "revenue"
	colRuntime             = "runtime"
	colSpokenLanguages     = "spoken_languages"
	colStatus              = "status"
	colTagline             = "tagline"
	colTitle               = "title"
	colVoteAverage         = "vote_average"
	colVoteCount           = "vote_count"
	colCast                = "cast"
	colCrew                = "crew"
	colDirector            = "director"
)

// requiredColumns sont les colonnes sans lesquelles on refuse de parser le fichier.
var requiredColumns = []string{colID, colTitle}

// ErrMissingColumn est renvoyée quand l'en-tête ne contient pas une colonne requise.
var ErrMissingColumn = errors.New("colonne manquante dans l'en-tête CSV")

// RowError décrit une ligne qui n'a pas pu être convertie en Movie.
// La ligne est ignorée, les autres sont conservées.
type RowError struct {
	Line int
	Err  error
}

func (e *RowError) Error() string { return fmt.Sprintf("ligne %d: %v", e.Line, e.Err) }
func (e *RowError) Unwrap() error { return e.Err }

// ParseMovie ouvre le fichier CSV et renvoie les films qu'il contient.
// Une erreur n'est renvoyée que si le fichier est illisible ou mal formé ;
// les lignes individuellement invalides sont journalisées et sautées.
func ParseMovie(path string) ([]models.Movie, error) {
	f, err := os.Open(path)
	ioutil.ReadFile("testdata/hello")
	if err != nil {
		return nil, fmt.Errorf("ouverture de %s: %w", path, err)
	}
	defer f.Close()

	return parseMovieFromCSV(f)
}

// parseMovieFromCSV lit le flux CSV ligne par ligne (sans tout charger en mémoire)
// et construit un Movie par ligne.
func parseMovieFromCSV(r io.Reader) ([]models.Movie, error) {
	reader := csv.NewReader(r)
	reader.ReuseRecord = true // évite une allocation par ligne

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("lecture de l'en-tête: %w", err)
	}
	columns, err := indexColumns(header)
	if err != nil {
		return nil, err
	}

	var movies []models.Movie
	for line := 2; ; line++ {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("ligne %d: %w", line, err)
		}

		movie, err := movieFromRow(row{columns: columns, values: record})
		if err != nil {
			slog.Warn("ligne CSV ignorée", "error", &RowError{Line: line, Err: err})
			continue
		}
		movies = append(movies, movie)
	}

	return movies, nil
}

// indexColumns associe chaque nom de colonne à sa position et vérifie
// la présence des colonnes requises.
func indexColumns(header []string) (map[string]int, error) {
	columns := make(map[string]int, len(header))
	for i, name := range header {
		columns[strings.TrimSpace(strings.ToLower(name))] = i
	}
	for _, name := range requiredColumns {
		if _, ok := columns[name]; !ok {
			return nil, fmt.Errorf("%w: %q", ErrMissingColumn, name)
		}
	}
	return columns, nil
}

// movieFromRow convertit une ligne en Movie. Seul un id invalide est une erreur :
// les autres champs vides ou mal formés prennent leur valeur zéro.
func movieFromRow(r row) (models.Movie, error) {
	id, err := strconv.Atoi(r.str(colID))
	if err != nil {
		return models.Movie{}, fmt.Errorf("id invalide %q: %w", r.str(colID), err)
	}

	releaseDate := r.str(colReleaseDate)

	return models.Movie{
		Index:               r.int(colIndex),
		ID:                  id,
		Title:               r.str(colTitle),
		Genre:               splitGenres(r.str(colGenres)),
		Year:                yearOf(releaseDate),
		Director:            r.str(colDirector),
		Overview:            r.str(colOverview),
		Popularity:          r.float(colPopularity),
		Revenue:             r.float(colRevenue),
		Runtime:             r.float(colRuntime),
		Status:              r.str(colStatus),
		Tagline:             r.str(colTagline),
		VoteAverage:         r.float(colVoteAverage),
		VoteCount:           r.int(colVoteCount),
		Cast:                r.rawList(colCast),
		Crew:                parsePythonNames(r.str(colCrew)),
		Keywords:            strings.Fields(r.str(colKeywords)),
		ProductionCompanies: parseJSONNames(r.str(colProductionCompanies)),
		ProductionCountries: parseJSONNames(r.str(colProductionCountries)),
		Homepage:            r.str(colHomepage),
		OriginalLanguage:    r.str(colOriginalLanguage),
		OriginalTitle:       r.str(colOriginalTitle),
		ReleaseDate:         releaseDate,
		SpokenLanguages:     parseJSONNames(r.str(colSpokenLanguages)),
		Budget:              r.float(colBudget),
	}, nil
}

// row donne un accès typé aux cellules d'une ligne, par nom de colonne.
type row struct {
	columns map[string]int
	values  []string
}

// str renvoie la cellule nettoyée, ou "" si la colonne est absente.
func (r row) str(col string) string {
	i, ok := r.columns[col]
	if !ok || i >= len(r.values) {
		return ""
	}
	return strings.TrimSpace(r.values[i])
}

func (r row) int(col string) int {
	v, _ := strconv.Atoi(r.str(col))
	return v
}

func (r row) float(col string) float64 {
	v, _ := strconv.ParseFloat(r.str(col), 64)
	return v
}

// rawList conserve la cellule entière comme unique élément : la colonne cast
// mélange prénoms et noms séparés par des espaces ("Sam Worthington Zoe Saldana"),
// il est impossible de retrouver les frontières entre acteurs.
func (r row) rawList(col string) []string {
	s := r.str(col)
	if s == "" {
		return nil
	}
	return []string{s}
}

// splitGenres découpe la colonne genres en liste de genres.
//
// TODO(human): implémenter le découpage. La colonne est de la forme
// "Action Adventure Fantasy Science Fiction" : les genres sont séparés par des
// espaces, mais certains genres contiennent eux-mêmes un espace
// ("Science Fiction", "TV Movie"). Un simple strings.Fields donne donc
// ["Science", "Fiction"], ce qui casse les filtres par genre.
// La fonction doit renvoyer nil pour une chaîne vide.
func splitGenres(s string) []string {
	return strings.Fields(s)
}

// yearOf extrait l'année d'une date "2009-12-10". Renvoie 0 si la date est vide
// ou mal formée.
func yearOf(date string) int {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return 0
	}
	return t.Year()
}

// parseJSONNames lit un tableau JSON d'objets et renvoie leurs champs "name".
// Exemple : [{"iso_3166_1": "US", "name": "United States of America"}] → ["United States of America"].
func parseJSONNames(s string) []string {
	if s == "" {
		return nil
	}
	var items []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte(s), &items); err != nil {
		return nil
	}
	var names []string // reste nil si aucun nom : cohérent avec rawList
	for _, it := range items {
		if it.Name != "" {
			names = append(names, it.Name)
		}
	}
	return names
}

// pythonNameRe capture la valeur de la clé 'name' dans un repr Python de dict.
// Python utilise des guillemets simples, sauf si la valeur en contient un
// ("Conan O'Brien"), auquel cas il bascule sur des guillemets doubles.
var pythonNameRe = regexp.MustCompile(`'name': (?:'([^']*)'|"([^"]*)")`)

// parsePythonNames extrait les "name" d'une liste de dicts sérialisée par Python
// (la colonne crew n'est pas du JSON valide).
func parsePythonNames(s string) []string {
	if s == "" {
		return nil
	}
	var names []string
	for _, m := range pythonNameRe.FindAllStringSubmatch(s, -1) {
		if m[1] != "" {
			names = append(names, m[1])
		} else if m[2] != "" {
			names = append(names, m[2])
		}
	}
	return names
}
