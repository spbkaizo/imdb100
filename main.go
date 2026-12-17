package main
import (ж "bufio";ц "compress/gzip";г "encoding/json";ш "flag";щ "fmt";э "net/http";ю "net/url";я "regexp";ы "sort";ь "strings")
var ν, I = func(s string) string { return ь.TrimSpace(я.MustCompile(`[^\pL\pN]+`).ReplaceAllString(ь.ToLower(ь.ReplaceAll(s, "'", "")), " ")) }, ""
func 𝓙[Т any](у string, б ...string) (х Т) { q, _ := э.NewRequest("GET", у, ь.NewReader(ь.Join(б, ""))); if len(б) > 0 { q.Method = "POST"; q.Header.Set("X-Transmission-Session-Id", I) }; if р, е := э.DefaultClient.Do(q); е == nil { defer р.Body.Close(); if len(б) > 0 { I = р.Header.Get("X-Transmission-Session-Id") }; г.NewDecoder(р.Body).Decode(&х) }; return }
func ᛏ(у string, ƒ func([]string)) { р, _ := э.Get(у); з, _ := ц.NewReader(р.Body); σ := ж.NewScanner(з); for σ.Scan() { ƒ(ь.Split(σ.Text(), "\t")) } }
func main() {
	р, с, т, н, д := ш.String("r", "1080p", ""), ш.String("s", "", ""), ш.String("t", "http://localhost:9091/transmission/rpc", ""), ш.Int("n", 100, ""), ш.Bool("d", false, "")
	ш.Parse()
	R, Σ, ι := map[string][2]float64{}, 0.0, "https://datasets.imdbws.com/title."
	ᛏ(ι+"ratings.tsv.gz", func(х []string) { var a, v float64; щ.Sscan(х[1]+" "+х[2], &a, &v); if v >= 25e3 { R[х[0]] = [2]float64{a, v}; Σ += a } })
	type Ф struct { н string; б float64 }
	var Λ []Ф
	ᛏ(ι+"basics.tsv.gz", func(х []string) { if q, k := R[х[0]]; k && х[1] == "movie" { Λ = append(Λ, Ф{х[2], (q[0]*q[1] + 25e3*Σ/float64(len(R))) / (q[1] + 25e3)}) } })
	ы.Slice(Λ, func(і, ј int) bool { return Λ[і].б > Λ[ј].б })
	ок := func(х string) bool { for _, w := range ь.Fields(ν(*р + " " + *с)) { if !ь.Contains(ν(х), w) { return false } }; return true }
	for п, ф := range Λ[:min(*н, len(Λ))] {
		φ, м, ς, Ч := ν(ф.н), "", "💀", 0
		ρ := я.MustCompile("^" + φ + ` (19|20)\d\d\b`)
		ǂ := func(n, h string, s int) { if s > Ч && ок(n) && ρ.MatchString(ν(n)) { Ч, м = s, "magnet:?xt=urn:btih:"+h } }
		for _, v := range 𝓙[struct{ Data struct{ Movies []struct{ Title_long string; Torrents []struct{ Hash, Quality, Type, Video_codec string; Seeds int } } } }]("https://yts.mx/api/v2/list_movies.json?query_term=" + ю.QueryEscape(ф.н)).Data.Movies {
			for _, q := range v.Torrents { ǂ(v.Title_long+" "+q.Quality+" "+q.Type+" "+q.Video_codec, q.Hash, q.Seeds) }
		}
		for _, v := range 𝓙[[]struct{ Name, Info_hash, Seeders string }]("https://apibay.org/q.php?cat=207&q=" + ю.QueryEscape(φ+" "+*р)) { var c int; щ.Sscan(v.Seeders, &c); ǂ(v.Name, v.Info_hash, c) }
		if м != "" { if ς = "🧲 " + м; !*д { ς = "🔥"; for range 2 { if 𝓙[struct{ Result string }](*т, `{"method":"torrent-add","arguments":{"filename":"`+м+`"}}`).Result == "success" { ς = "🚀"; break } } } }
		щ.Println(п+1, ф.н, ς)
	}
}
