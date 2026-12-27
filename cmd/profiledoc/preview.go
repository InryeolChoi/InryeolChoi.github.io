package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type credential struct {
	Title  localized
	Period string
	Detail localized
}

type editorialPreview struct {
	Profile          profile
	Kind             string
	Locale           string
	Title            string
	ProfileTitle     string
	SkillsTitle      string
	CareerTitle      string
	ProjectsTitle    string
	CredentialsTitle string
	Filename         string
	Projects         []project
	NextProjects     []project
	Credentials      []credential
}

func (v editorialPreview) Continuation() editorialPreview {
	v.Projects = v.NextProjects
	return v
}

// HeaderLinks returns the GitHub profile and personal website for the masthead.
func (v editorialPreview) HeaderLinks() []link {
	var selected []link
	for _, l := range v.Profile.Links {
		if l.Label == "GitHub" || l.Label == "Website" {
			selected = append(selected, link{l.Label, strings.TrimSuffix(l.URL, "/")})
		}
	}
	return selected
}

func editorialViews(data profile, credentials []credential, previewsOnly bool) []editorialPreview {
	var selected []project
	for _, p := range data.Projects {
		if p.CV {
			selected = append(selected, p)
		}
	}
	if len(data.Projects) < 4 || len(selected) < 1 {
		return nil
	}
	var views []editorialPreview
	for _, locale := range locales {
		if previewsOnly && locale != "ko" {
			continue
		}
		for _, kind := range media {
			v := editorialPreview{Profile: data, Locale: locale, Kind: kind,
				Filename: data.Documents[locale][kind]}
			if locale == "ko" {
				v.ProfileTitle, v.CareerTitle, v.CredentialsTitle = "프로필", "경력", "교육·자격·활동"
				if kind == "cv" {
					v.Title, v.ProjectsTitle = "이력서", "주요 프로젝트"
					v.SkillsTitle, v.CredentialsTitle = "기술 스택", "학력·자격·수상"
				} else {
					v.Title, v.ProjectsTitle = "기술 포트폴리오", "프로젝트"
				}
			} else {
				v.ProfileTitle, v.CareerTitle, v.CredentialsTitle = "Professional Summary", "Career", "Education, Credentials, and Activities"
				if kind == "cv" {
					v.Title, v.ProjectsTitle = "CV", "Selected Projects"
					v.SkillsTitle, v.CareerTitle, v.CredentialsTitle = "Technical Skills", "Professional Experience", "Education, Certifications & Awards"
				} else {
					v.Title, v.ProjectsTitle = "Technical Portfolio", "Projects"
				}
			}
			var remaining []project
			if kind == "cv" {
				firstPage := min(3, len(selected))
				if previewsOnly {
					firstPage = 1
				}
				v.Projects, remaining = selected[:firstPage], selected[firstPage:]
			} else {
				v.Projects, remaining = data.Projects[:4], data.Projects[4:]
			}
			if previewsOnly {
				v.Filename = kind + "-ko-preview.pdf"
			} else {
				v.NextProjects, v.Credentials = remaining, credentials
			}
			views = append(views, v)
		}
	}
	return views
}

func runEditorial(out, fontDir, chrome string, previewsOnly bool) error {
	data, err := loadProfile()
	if err != nil {
		return err
	}
	draftBytes, err := os.ReadFile("profile/document-draft.json")
	if err != nil {
		return err
	}
	var draft struct {
		Projects    []project
		Career      []role
		Credentials []credential
	}
	if err := json.Unmarshal(draftBytes, &draft); err != nil {
		return err
	}
	data.Career = draft.Career
	links := make(map[string][]link)
	for _, p := range data.Projects {
		links[p.ID] = p.Links
	}
	for i := range draft.Projects {
		p := &draft.Projects[i]
		p.Links = links[p.ID]
		if len(p.Links) == 0 {
			return fmt.Errorf("no links in profile.json for project %q", p.ID)
		}
	}
	data.Projects = draft.Projects
	if fontDir == "" {
		return fmt.Errorf("-preview-fonts must point to a folder with the 400, 600, and 700 TTF weights for Noto Sans KR and Inter")
	}
	chrome, err = exec.LookPath(chrome)
	if err != nil {
		return err
	}
	directory := "templates/profiledoc/editorial-preview"
	layout, err := template.New("preview").Funcs(template.FuncMap{"join": strings.Join, "bare": func(s string) string { return strings.TrimPrefix(s, "https://") }}).ParseGlob(filepath.Join(directory, "*.html"))
	if err != nil {
		return err
	}
	out, err = filepath.Abs(out)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(out, ".editorial-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)

	fontNames := []string{
		"Inter-400.ttf", "Inter-600.ttf", "Inter-700.ttf",
		"NotoSansKR-400.ttf", "NotoSansKR-600.ttf", "NotoSansKR-700.ttf",
	}
	files := map[string]string{"print.css": filepath.Join(directory, "print.css")}
	for _, name := range fontNames {
		files[name] = filepath.Join(fontDir, name)
	}
	for name, path := range files {
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(stage, name), content, 0o600); err != nil {
			return err
		}
	}

	previews := editorialViews(data, draft.Credentials, previewsOnly)
	if len(previews) == 0 {
		return fmt.Errorf("the editorial layout requires four portfolio projects and one selected CV project")
	}

	for _, preview := range previews {
		stem := strings.TrimSuffix(preview.Filename, ".pdf")
		htmlPath := filepath.Join(stage, stem+".html")
		htmlFile, err := os.Create(htmlPath)
		if err != nil {
			return err
		}
		renderErr := layout.ExecuteTemplate(htmlFile, "document", preview)
		closeErr := htmlFile.Close()
		if renderErr != nil {
			return renderErr
		}
		if closeErr != nil {
			return closeErr
		}

		pdfPath := filepath.Join(stage, stem+".pdf")
		document := url.URL{Scheme: "file", Path: filepath.ToSlash(htmlPath)}
		command := exec.Command(chrome,
			"--headless",
			"--disable-background-networking",
			"--no-first-run",
			"--allow-file-access-from-files",
			"--no-pdf-header-footer",
			"--export-tagged-pdf",
			"--user-data-dir="+filepath.Join(stage, "chrome-profile"),
			"--print-to-pdf="+pdfPath,
			document.String(),
		)
		if output, err := command.CombinedOutput(); err != nil {
			return fmt.Errorf("print %s: %w\n%s", preview.Kind, err, output)
		}
	}

	for _, preview := range previews {
		name := preview.Filename
		path := filepath.Join(out, name)
		if err := os.Rename(filepath.Join(stage, name), path); err != nil {
			return err
		}
		fmt.Println(path)
	}
	return nil
}
