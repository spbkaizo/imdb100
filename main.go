package main

import (ж "bufio";ц "compress/gzip";г "encoding/json";ш "flag";щ "fmt";э "net/http";ю "net/url";я "regexp";ы "sort";ъ "strconv";ь "strings")

var ν, 𝓜 = func(s string) string { return ь.TrimSpace(я.MustCompile(`[^\p{L}\p{N}]+`).ReplaceAllString(ь.ToLower(ь.ReplaceAll(s, "'", "")), " ")) }, "magnet:?xt=urn:btih:"

func 𝓙[Т any](у string) (х Т) { if р, е := э.Get(у); е == nil { defer р.Body.Close(); г.NewDecoder(р.Body).Decode(&х) }; return }
func ᛏ(у string, ƒ func([]string)) { р, _ := э.Get(у); з, _ := ц.NewReader(р.Body); σ := ж.NewScanner(з); for σ.Scan() { ƒ(ь.Split(σ.Text(), "\t")) } }

func main() {
	р, с, т, н, д := ш.String("r", "1080p", "res"), ш.String("s", "", "spec"), ш.String("t", "http://localhost:9091/transmission/rpc", "rpc url"), ш.Int("n", 100, "n"), ш.Bool("d", false, "dry")
	ш.Parse()
	R, Σ, ι, I := map[string][2]float64{}, 0.0, "https://datasets.imdbws.com/title.", ""
	ᛏ(ι+"ratings.tsv.gz", func(х []string) { a, _ := ъ.ParseFloat(х[1], 64); v, _ := ъ.ParseFloat(х[2], 64); if v >= 25e3 { R[х[0]] = [2]float64{a, v}; Σ += a } })
	type Ф struct { н string; б float64 }
	var Λ []Ф
	ᛏ(ι+"basics.tsv.gz", func(х []string) { if q, k := R[х[0]]; k && х[1] == "movie" { Λ = append(Λ, Ф{х[2], (q[0]*q[1] + 25e3*Σ/float64(len(R))) / (q[1] + 25e3)}) } })
	ы.Slice(Λ, func(і, ј int) bool { return Λ[і].б > Λ[ј].б })
	ок := func(х string) bool { for _, w := range ь.Fields(ν(*р + " " + *с)) { if !ь.Contains(ν(х), w) { return false } }; return true }
	for п, ф := range Λ[:min(*н, len(Λ))] {
		φ, м, ς, Ч := ν(ф.н), "", "💀", 0
		for _, v := range 𝓙[struct{ Data struct{ Movies []struct{ Title string; Torrents []struct{ Hash, Quality, Type, Video_codec string } } } }]("https://yts.mx/api/v2/list_movies.json?query_term=" + ю.QueryEscape(ф.н)).Data.Movies {
			for _, q := range v.Torrents { if ν(v.Title) == φ && ок(q.Quality+q.Type+q.Video_codec) { м = 𝓜 + q.Hash } }
		}
		for _, v := range 𝓙[[]struct{ Name, Info_hash, Seeders string }]("https://apibay.org/q.php?cat=207&q=" + ю.QueryEscape(φ+" "+*р)) {
			if c, _ := ъ.Atoi(v.Seeders); м == "" && c > Ч && ок(v.Name) && я.MustCompile("^"+φ+` (19|20)\d\d\b`).MatchString(ν(v.Name)) { Ч, ς = c, 𝓜+v.Info_hash }
		}
		if м == "" && ς != "💀" { м = ς }
		if ς = "💀"; м != "" { if ς = "🧲 " + м; !*д { ς = "🔥"; for k := 0; k < 2; k++ { q, _ := э.NewRequest("POST", *т, ь.NewReader(`{"method":"torrent-add","arguments":{"filename":"`+м+`"}}`)); q.Header.Set("X-Transmission-Session-Id", I); if o, e := э.DefaultClient.Do(q); e == nil { var z struct{ Result string }; г.NewDecoder(o.Body).Decode(&z); o.Body.Close(); if o.StatusCode == 409 { I = o.Header.Get("X-Transmission-Session-Id") } else if z.Result == "success" { ς = "🚀"; break } } } } }
		щ.Println(п+1, ф.н, ς)
	}
}
