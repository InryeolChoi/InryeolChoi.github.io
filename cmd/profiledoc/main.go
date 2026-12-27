package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/template"
)

type localized map[string]string
type localizedList map[string][]string

type link struct {
	Label string
	URL   string
}

type skill struct {
	Label string
	Value string
}

type project struct {
	ID      string
	Title   localized
	Period  localized
	Stack   []string
	Summary localized
	Bullets localizedList
	Detail  localizedList
	Note    localized
	Links   []link
	CV      bool
}

type auditCase struct {
	ID            string
	Title         localized
	Stack         []string
	Summary       localized
	PortfolioOnly bool
}

type role struct {
	ID      string
	Title   localized
	Period  localized
	Summary localized
	Cases   []auditCase
}

type milestone struct {
	ID     string
	Kind   string
	Year   int
	Period string
	Title  localized
	Detail localized
	More   localizedList
}

type profile struct {
	Name            localized
	Direction       string
	Tagline         string
	Location        localized
	Email           string
	Company         localized
	WebIntro        localizedList
	DocumentSummary localized
	Links           []link
	Skills          []skill
	Interests       localized
	Documents       map[string]map[string]string
	Projects        []project
	Career          []role
	Timeline        []milestone
}

type view struct {
	Profile  profile
	Locale   string
	Projects []project
}

var locales = []string{"ko", "en"}
var media = []string{"cv", "portfolio"}
var filenamePattern = regexp.MustCompile(`^[a-z0-9-]+\.pdf$`)
var idPattern = regexp.MustCompile(`^[a-z0-9_]+(-[a-z0-9_]+)*$`)

var texEscaper = strings.NewReplacer(
	`\`, `\textbackslash{}`,
	"{", `\{`,
	"}", `\}`,
	"#", `\#`,
	"$", `\$`,
	"%", `\%`,
	"&", `\&`,
	"_", `\_`,
	"~", `\textasciitilde{}`,
	"^", `\textasciicircum{}`,
)

func main() {
	out := flag.String("out", "public/downloads", "PDF output directory")
	pdfOnly := flag.Bool("pdf-only", false, "skip the Vite site build")
	previewOut := flag.String("preview-out", "", "generate only the two Korean editorial first-page previews in this directory")
	editorialOut := flag.String("editorial-out", "", "generate the four approved editorial PDFs in this directory")
	previewFonts := flag.String("preview-fonts", "", "directory containing the static Noto Sans KR and Inter preview fonts")
	chrome := flag.String("chrome", "chromium", "Chromium executable for the previews")
	flag.Parse()
	var err error
	if *previewOut != "" && *editorialOut != "" {
		err = errors.New("choose either -preview-out or -editorial-out")
	} else if *editorialOut != "" {
		err = runEditorial(*editorialOut, *previewFonts, *chrome, false)
	} else if *previewOut != "" {
		err = runEditorial(*previewOut, *previewFonts, *chrome, true)
	} else {
		err = run(*out, *pdfOnly)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func loadProfile() (profile, error) {
	input, err := os.Open("profile/profile.json")
	if err != nil {
		return profile{}, err
	}
	defer input.Close()
	var data profile
	decoder := json.NewDecoder(input)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&data); err != nil {
		return profile{}, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return profile{}, errors.New("profile.json must contain one JSON object")
	}
	if err := data.validate(); err != nil {
		return profile{}, err
	}

	return data, nil
}

func run(out string, pdfOnly bool) error {
	if !pdfOnly && filepath.Clean(out) != filepath.Clean("public/downloads") {
		return errors.New("use -pdf-only with a custom -out directory")
	}

	data, err := loadProfile()
	if err != nil {
		return err
	}

	renderer, err := exec.LookPath("xelatex")
	if err != nil {
		return errors.New("XeLaTeX is required. Add the TeX binaries to PATH")
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(out, ".profiledoc-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)

	var filenames []string
	for _, language := range locales {
		for _, kind := range media {
			filename := data.Documents[language][kind]
			if err := render(renderer, stage, filename, kind, language, data); err != nil {
				return err
			}
			filenames = append(filenames, filename)
		}
	}
	for _, filename := range filenames {
		path := filepath.Join(out, filename)
		if err := os.Rename(filepath.Join(stage, filename), path); err != nil {
			return err
		}
		fmt.Println(path)
	}
	if pdfOnly {
		return nil
	}

	build := exec.Command("npm", "run", "build")
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	return build.Run()
}

func render(renderer, stage, filename, kind, language string, data profile) error {
	dir := "templates/profiledoc"
	funcs := template.FuncMap{
		"tex":  texEscaper.Replace,
		"join": strings.Join,
	}
	templates, err := template.New("document").Delims("[[[", "]]]").Funcs(funcs).Option("missingkey=error").ParseFiles(
		filepath.Join(dir, "shared.tex.tmpl"),
		filepath.Join(dir, kind+".tex.tmpl"),
		filepath.Join(dir, language+".tex.tmpl"),
	)
	if err != nil {
		return err
	}

	projects := data.Projects
	if kind == "cv" {
		projects = slices.DeleteFunc(slices.Clone(projects), func(p project) bool { return !p.CV })
		data.Career = slices.Clone(data.Career)
		for i, item := range data.Career {
			data.Career[i].Cases = slices.DeleteFunc(slices.Clone(item.Cases), func(c auditCase) bool { return c.PortfolioOnly })
		}
	}
	var source bytes.Buffer
	if err := templates.ExecuteTemplate(&source, kind, view{data, language, projects}); err != nil {
		return err
	}
	base := strings.TrimSuffix(filename, ".pdf")
	if err := os.WriteFile(filepath.Join(stage, base+".tex"), source.Bytes(), 0o600); err != nil {
		return err
	}

	command := exec.Command(renderer, "-no-shell-escape", "-interaction=nonstopmode", "-halt-on-error", base+".tex")
	command.Dir = stage
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("render %s: %w\n%s", filename, err, output)
	}
	log, err := os.ReadFile(filepath.Join(stage, base+".log"))
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(log), "\n") {
		if strings.Contains(line, "Missing character:") || strings.Contains(line, "Overfull \\hbox") {
			return fmt.Errorf("render %s: %s", filename, line)
		}
	}
	return nil
}

func (data profile) validate() error {
	var errs []error
	check := func(ok bool, where string) {
		if !ok {
			errs = append(errs, fmt.Errorf("invalid or missing %s", where))
		}
	}
	checkText := func(value localized, where string) {
		check(len(value) == len(locales), where+" locales")
		for _, language := range locales {
			check(strings.TrimSpace(value[language]) != "", where+" "+language)
		}
	}
	checkLinks := func(links []link, where string) {
		check(len(links) > 0, where+" links")
		for _, item := range links {
			u, err := url.Parse(item.URL)
			check(err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && item.Label != "", where+" HTTPS link")
		}
	}
	ids := make(map[string]bool)
	checkID := func(id string) {
		check(idPattern.MatchString(id) && !ids[id], "ID "+id)
		ids[id] = true
	}

	checkText(data.Name, "name")
	checkText(data.Location, "location")
	checkText(data.DocumentSummary, "document summary")
	check(strings.TrimSpace(data.Tagline) != "", "tagline")
	check(len(data.WebIntro) == len(locales) && len(data.WebIntro["ko"]) == len(data.WebIntro["en"]), "website intro locales")
	for _, language := range locales {
		check(len(data.WebIntro[language]) > 0, "website intro "+language)
		for _, paragraph := range data.WebIntro[language] {
			check(strings.TrimSpace(paragraph) != "", "website intro paragraph "+language)
		}
	}
	checkText(data.Company, "company")
	check(data.Direction != "" && strings.Contains(data.Email, "@"), "direction or email")
	checkLinks(data.Links, "profile")
	for i, want := range []string{"GitHub", "Blog", "Website"} {
		check(len(data.Links) > i && data.Links[i].Label == want, "profile link "+want)
	}
	check(len(data.Links) == 3, "profile link count")
	check(len(data.Skills) > 0, "skills")
	for _, entry := range data.Skills {
		check(entry.Label != "" && entry.Value != "", "skill")
	}

	names := make(map[string]bool)
	for _, language := range locales {
		for _, kind := range media {
			name := data.Documents[language][kind]
			check(filenamePattern.MatchString(name) && !names[name], "filename "+language+"/"+kind)
			names[name] = true
		}
	}
	check(len(data.Projects) > 0 && slices.ContainsFunc(data.Projects, func(p project) bool { return p.CV }), "project selection")
	for _, p := range data.Projects {
		checkID(p.ID)
		checkText(p.Title, p.ID+" title")
		checkText(p.Period, p.ID+" period")
		checkText(p.Summary, p.ID+" summary")
		check(len(p.Stack) > 0, p.ID+" stack")
		checkLinks(p.Links, p.ID)
		check(len(p.Bullets["ko"]) == len(p.Bullets["en"]), p.ID+" translated bullets")
		for _, language := range locales {
			items := p.Bullets[language]
			check(len(items) > 0 && len(items) <= 3, p.ID+" bullet count")
			for _, item := range items {
				check(strings.TrimSpace(item) != "", p.ID+" bullet")
			}
		}
	}
	check(len(data.Career) > 0, "career")
	for _, r := range data.Career {
		checkID(r.ID)
		checkText(r.Title, r.ID+" title")
		checkText(r.Period, r.ID+" period")
		checkText(r.Summary, r.ID+" summary")
		for _, item := range r.Cases {
			checkID(item.ID)
			checkText(item.Title, item.ID+" title")
			checkText(item.Summary, item.ID+" summary")
		}
	}
	lastPeriod := ""
	for _, event := range data.Timeline {
		checkID(event.ID)
		checkText(event.Title, event.ID+" title")
		checkText(event.Detail, event.ID+" detail")
		check(event.Year > 1900 && strings.HasPrefix(event.Period, fmt.Sprint(event.Year)) && event.Period >= lastPeriod, event.ID+" timeline order")
		check(slices.Contains([]string{"education", "service", "certification", "learning", "award"}, event.Kind), event.ID+" kind")
		check(len(event.More["ko"]) == len(event.More["en"]), event.ID+" translated details")
		lastPeriod = event.Period
	}
	return errors.Join(errs...)
}
