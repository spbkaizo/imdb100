package main

import ("bufio";"bytes";"compress/gzip";"sort";"strconv";"encoding/base64";"encoding/json";"flag";"fmt";"html";"io";"net/http";"net/url";"os";"regexp";"strings";"unicode")

func Ж(м, у string, т []byte, з ...string) (б []byte, к int, ш http.Header) {
	р, _ := http.NewRequest(м, у, bytes.NewReader(т)); р.Header.Set("User-Agent", "Mozilla/5.0 (compatible; imdb100)")
	for и := 0; и+1 < len(з); и += 2 { р.Header.Set(з[и], з[и+1]) }
	if о, ε := http.DefaultClient.Do(р); ε == nil { defer о.Body.Close(); б, _ = io.ReadAll(о.Body); к, ш = о.StatusCode, о.Header }
	return
}
func 𝓙[Т any](б []byte) (х Т) { json.Unmarshal(б, &х); return }
func ν(с string) string { return strings.Join(strings.Fields(strings.Map(func(р rune) rune { if unicode.IsLetter(р) || unicode.IsDigit(р) { return unicode.ToLower(р) }; return ' ' }, strings.NewReplacer("'", "", "’", "").Replace(html.UnescapeString(с)))), " ") }
func ᛏ(у string, ƒ func([]string)) {
	о, ε := http.Get(у); if ε != nil { return }; defer о.Body.Close()
	г, ε := gzip.NewReader(о.Body); if ε != nil { return }
	σ := bufio.NewScanner(г); σ.Buffer(make([]byte, 1<<20), 1<<20)
	for σ.Scan() { if х := strings.Split(σ.Text(), "\t"); len(х) > 2 { ƒ(х) } }
}
func getenv(κ, δ string) string { if в := os.Getenv(κ); в != "" { return в }; return δ }

func main() {
	р, с, т, у := flag.String("r", "1080p", "resolution: 720p|1080p|2160p"), flag.String("s", "", "spec tokens e.g. 'bluray x265'"), flag.String("t", "http://localhost:9091/transmission/rpc", "transmission rpc url"), flag.String("u", "", "user:pass")
	н, д := flag.Int("n", 100, "how many films"), flag.Bool("d", false, "dry run: print magnets only")
	flag.Parse()
	τ := strings.Fields(ν(*р + " " + *с))
	// IMDb Top chart formula on the official datasets: movies, >=25k votes, weighted rating (m=25000)
	ρ, Σ := map[string][2]float64{}, 0.0
	ᛏ("https://datasets.imdbws.com/title.ratings.tsv.gz", func(х []string) { r, _ := strconv.ParseFloat(х[1], 64); v, _ := strconv.ParseFloat(х[2], 64); if v >= 25000 { ρ[х[0]] = [2]float64{r, v}; Σ += r } })
	type Ф struct{ н string; б float64 }
	var Λ []Ф
	ᛏ("https://datasets.imdbws.com/title.basics.tsv.gz", func(х []string) { if q, ok := ρ[х[0]]; ok && х[1] == "movie" { Λ = append(Λ, Ф{х[2], q[1]/(q[1]+25000)*q[0] + 25000/(q[1]+25000)*Σ/float64(len(ρ))}) } })
	sort.Slice(Λ, func(і, ј int) bool { return Λ[і].б > Λ[ј].б })
	var Ω []string
	for _, ё := range Λ { Ω = append(Ω, ё.н) }
	if len(Ω) == 0 { fmt.Fprintln(os.Stderr, "💀 could not fetch IMDb datasets"); os.Exit(1) }
	ок := func(с string) bool { for _, ъ := range τ { if !strings.Contains(ν(с), ъ) { return false } }; return true }
	тр := ""; for _, ь := range []string{"tracker.opentrackr.org:1337", "open.tracker.cl:1337", "tracker.torrent.eu.org:451", "exodus.desync.com:6969"} { тр += "&tr=" + url.QueryEscape("udp://"+ь+"/announce") }
	𝓜 := func(х, ш string) string { return "magnet:?xt=urn:btih:" + х + "&dn=" + url.QueryEscape(ш) + тр }
	ʂ := func(ф string) string {
		φ := ν(ф)
		for _, ё := range 𝓙[struct{ Data struct{ Movies []struct{ Title, Title_long string; Torrents []struct{ Hash, Quality, Type, Video_codec string } } } }](func() []byte { б, _, _ := Ж("GET", getenv("YTS", "https://yts.mx")+"/api/v2/list_movies.json?query_term="+url.QueryEscape(ф), nil); return б }()).Data.Movies {
			for _, щ := range ё.Torrents { if ν(ё.Title) == φ && ок(щ.Quality+" "+щ.Type+" "+щ.Video_codec) { return 𝓜(щ.Hash, ё.Title_long+" "+щ.Quality) } }
		}
		б, _, _ := Ж("GET", getenv("BAY", "https://apibay.org")+"/q.php?cat=207&q="+url.QueryEscape(φ+" "+*р), nil)
		ᛉ, ᛟ := regexp.MustCompile(`^`+regexp.QuoteMeta(φ)+` (19|20)\d\d\b`), 0
		ᚱ := ""
		for _, ʘ := range 𝓙[[]struct{ Name, Info_hash, Seeders string }](б) {
			var ᛋ int; fmt.Sscan(ʘ.Seeders, &ᛋ)
			if ᛉ.MatchString(ν(ʘ.Name)) && ок(ʘ.Name) && ᛋ > ᛟ && len(ʘ.Info_hash) == 40 { ᛟ, ᚱ = ᛋ, 𝓜(ʘ.Info_hash, ʘ.Name) }
		}
		return ᚱ
	}
	ʐ := func(μ string) string {
		β, _ := json.Marshal(map[string]any{"method": "torrent-add", "arguments": map[string]any{"filename": μ}})
		η := []string{"Content-Type", "application/json"}
		if *у != "" { η = append(η, "Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(*у))) }
		for ι := 0; ι < 3; ι++ {
			о, к, ш := Ж("POST", *т, β, η...)
			if к == 409 { η = append(η, "X-Transmission-Session-Id", ш.Get("X-Transmission-Session-Id")); continue }
			return 𝓙[struct{ Result string }](о).Result
		}
		return "unreachable"
	}
	for ι, ф := range Ω[:min(*н, len(Ω))] {
		if μ := ʂ(ф); μ == "" { fmt.Printf("💀 %3d %s\n", ι+1, ф) } else if *д { fmt.Printf("🧲 %3d %s\n%s\n", ι+1, ф, μ) } else if ς := ʐ(μ); ς == "success" { fmt.Printf("🚀 %3d %s\n", ι+1, ф) } else { fmt.Printf("🔥 %3d %s: %s\n", ι+1, ф, ς) }
	}
}
