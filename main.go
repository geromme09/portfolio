package main

import (
	"html/template"
	"log"
	"net/http"
	"time"
)

type Project struct {
	Title       string
	Summary     string
	Description string
	Stack       []string
	Role        string
	Outcome     string
	Featured    bool
}

type ViewData struct {
	Title            string
	CurrentYear      int
	ActivePage       string
	Intro            string
	Projects         []Project
	FeaturedProjects []Project
}

func main() {
	tmpl := template.Must(template.ParseGlob("templates/*.html"))

	projects := []Project{
		{
			Title:       "Payments Dashboard",
			Summary:     "A financial operations dashboard for tracking payouts, disputes, and settlement activity.",
			Description: "Built for internal teams who needed a clean way to monitor payment workflows in real time without jumping between tools.",
			Stack:       []string{"Go", "PostgreSQL", "HTMX", "Tailwind"},
			Role:        "Backend-heavy full-stack developer",
			Outcome:     "Reduced support follow-ups by making payment status and exception handling easier to review.",
			Featured:    true,
		},
		{
			Title:       "Inventory Sync Service",
			Summary:     "A sync service that connected warehouse stock data across multiple sales channels.",
			Description: "Focused on reliability, observability, and clean failure handling for a workflow that ran on a tight schedule.",
			Stack:       []string{"Go", "Redis", "Docker", "REST APIs"},
			Role:        "Go developer",
			Outcome:     "Improved data consistency and lowered manual reconciliation work for operations teams.",
			Featured:    true,
		},
		{
			Title:       "Team Knowledge Hub",
			Summary:     "An internal documentation portal for onboarding, playbooks, and operational references.",
			Description: "Designed to make internal knowledge easier to scan, search, and maintain as the team grew.",
			Stack:       []string{"Go", "SQLite", "HTML Templates", "Tailwind"},
			Role:        "Full-stack developer",
			Outcome:     "Made onboarding smoother and reduced repeated questions across the team.",
			Featured:    false,
		},
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	mux.HandleFunc("/", renderPage(tmpl, "home", func() ViewData {
		return baseData("Home", "home", projects)
	}))
	mux.HandleFunc("/projects", renderPage(tmpl, "projects", func() ViewData {
		return baseData("Projects", "projects", projects)
	}))
	mux.HandleFunc("/about", renderPage(tmpl, "about", func() ViewData {
		return baseData("About", "about", projects)
	}))
	mux.HandleFunc("/contact", renderPage(tmpl, "contact", func() ViewData {
		return baseData("Contact", "contact", projects)
	}))

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	log.Println("portfolio running on http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}

func renderPage(tmpl *template.Template, page string, data func() ViewData) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/"+page {
			if err := tmpl.ExecuteTemplate(w, page, data()); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}

		http.NotFound(w, r)
	}
}

func baseData(title, activePage string, projects []Project) ViewData {
	featured := make([]Project, 0, len(projects))
	for _, project := range projects {
		if project.Featured {
			featured = append(featured, project)
		}
	}

	return ViewData{
		Title:            title,
		CurrentYear:      time.Now().Year(),
		ActivePage:       activePage,
		Intro:            "Go developer building reliable products with thoughtful user experiences and clean backend systems.",
		Projects:         projects,
		FeaturedProjects: featured,
	}
}
