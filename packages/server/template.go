package server

import (
	"fmt"
	"html/template"
	"log"
	"os"

	"github.com/aaxvv/mcserverstatuspage/packages/config"
	"github.com/aaxvv/mcserverstatuspage/templates"
)

var pageTemplate = template.Must(template.New("main.template.html").Parse(templates.EmbedTemplate))

func GetTemplate() *template.Template {
	var templ = pageTemplate
	if *config.FlagDebug {
		templateContent, err := os.ReadFile("templates/main.template.html")
		if err != nil {
			log.Fatal(err)
		}

		templ, err = template.New("Main").Parse(string(templateContent))
		if err != nil {
			log.Println("Failed to parse template", err)
			return template.Must(template.New("Error").Parse(fmt.Sprintf("Failed to parse template: %s", err)))
		}
	}

	return templ
}
