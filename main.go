package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"
)

type Page struct {
	Message string
	Config  Config
}

//go:embed public/**
var content embed.FS
var templates = template.Must(template.ParseFS(content, "public/*.html"))
var client = &http.Client{}
var config = parseConfig()
var logger *log.Logger = log.Default()

type Config struct {
	Bedrock string
	Other   string
	Java    string
}

func parseConfig() Config {
	var bedrock, _ = os.LookupEnv("BEDROCK")
	var other, _ = os.LookupEnv("OTHER")
	var java, _ = os.LookupEnv("JAVA")
	return Config{
		Bedrock: bedrock,
		Other:   other,
		Java:    java,
	}
}

func getWebhookUrl(edition string) *string {
	switch edition {
	case "bedrock":
		return &config.Bedrock
	case "other":
		return &config.Other
	case "java":
		return &config.Java
	default:
		return nil
	}
}

func renderTemplate(w http.ResponseWriter, tmpl string, p *Page) {
	err := templates.ExecuteTemplate(w, tmpl, p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func addSecurityHeaders(headers http.Header) {
	headers.Set(
		"Content-Security-Policy",
		"img-src 'self' data:; script-src-elem 'unsafe-inline'",
	)
	headers.Set("Cross-Origin-Opener-Policy", "same-origin")
	headers.Set("Cross-Origin-Resource-Policy", "same-origin")
	headers.Set(
		"Permissions-Policy",
		"accelerometer=(), camera=(), geolocation=(), gyroscope=(), microphone=(), payment=()",
	)
	headers.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	headers.Set("X-Content-Type-Options", "nosniff")
	headers.Set("X-Frame-Options", "SAMEORIGIN")
	headers.Set("Content-Language", "en-US")
}

// Minecraft was released on May 13, 2009
// We are setting the limit to 01/01/2009 to give some leanway
// const minimumReleaseDate = new Date(2009, 0, 1).getTime();
var minimumReleaseDate = time.Date(2009, time.January, 1, 0, 0, 0, 0, time.UTC)

func validateGameRequestBody(body url.Values) bool {
	return (body.Has("edition") &&
		body.Has("game") &&
		body.Has("website") &&
		body.Has("video") &&
		body.Has("rules") &&
		body.Has("aboutme") &&
		body.Has("notes") &&
		body.Has("author") &&
		body.Has("releasedate"))
}

type Message struct {
	Username        *string          `json:"username,omitempty"`
	AvatarUrl       *string          `json:"avatar_url,omitempty"`
	Content         *string          `json:"content,omitempty"`
	ThreadName      *string          `json:"thread_name,omitempty"`
	Embeds          *[]Embed         `json:"embeds,omitempty"`
	AllowedMentions *AllowedMentions `json:"allowed_mentions,omitempty"`
}

type Embed struct {
	Title       *string    `json:"title,omitempty"`
	Url         *string    `json:"url,omitempty"`
	Description *string    `json:"description,omitempty"`
	Color       *int       `json:"color,omitempty"`
	Author      *Author    `json:"author,omitempty"`
	Fields      *[]Field   `json:"fields,omitempty"`
	Thumbnail   *Thumbnail `json:"thumbnail,omitempty"`
	Image       *Image     `json:"image,omitempty"`
	Footer      *Footer    `json:"footer,omitempty"`
}

type Author struct {
	Name    *string `json:"name,omitempty"`
	Url     *string `json:"url,omitempty"`
	IconUrl *string `json:"icon_url,omitempty"`
}

type Field struct {
	Name   *string `json:"name,omitempty"`
	Value  *string `json:"value,omitempty"`
	Inline *bool   `json:"inline,omitempty"`
}

type Thumbnail struct {
	Url *string `json:"url,omitempty"`
}

type Image struct {
	Url *string `json:"url,omitempty"`
}

type Footer struct {
	Text    *string `json:"text,omitempty"`
	IconUrl *string `json:"icon_url,omitempty"`
}

type AllowedMentions struct {
	Parse *[]string `json:"parse,omitempty"`
	Users *[]string `json:"users,omitempty"`
	Roles *[]string `json:"roles,omitempty"`
}

type Game struct {
	Edition     string
	Name        string
	Website     string
	Video       string
	Rules       string
	Aboutme     string
	Notes       string
	Author      string
	Releasedate *time.Time
}

func isEmpty(s string) bool {
	return s == ""
}

func parseGame(body url.Values) (*Game, error) {
	var err error
	if !validateGameRequestBody(body) {
		return nil, errors.New("Missing required fields")
	}
	var releasedate time.Time
	var releasedateString string = body.Get("releasedate")
	var edition string = body.Get("edition")
	var game string = body.Get("game")
	var website string = body.Get("website")
	var video string = body.Get("video")
	var rules string = body.Get("rules")
	var aboutme string = body.Get("aboutme")
	var notes string = body.Get("notes")
	var author string = body.Get("author")

	if isEmpty(game) {
		game = "No game/map provided"
	}

	if isEmpty(website) {
		website = "No website provided"
	}

	if isEmpty(video) {
		video = "No video provided"
	}

	if isEmpty(rules) {
		rules = "No rules provided"
	}

	if isEmpty(aboutme) {
		aboutme = "No about me provided"
	}

	if isEmpty(notes) {
		notes = "No additional notes provided"
	}

	if isEmpty(author) {
		author = "No author provided"
	}

	if isEmpty(releasedateString) {
		return nil, errors.New("Release date required")
	} else {
		releasedate, err = time.Parse(time.DateOnly, releasedateString)
		if err != nil {
			return nil, err
		}
		if releasedate.Before(minimumReleaseDate) {
			return nil, errors.New("Invalid release date")
		}
	}

	if edition != "bedrock" && edition != "java" && edition != "other" {
		return nil, errors.New("Invalid edition")
	}

	return &Game{
		Edition:     edition,
		Name:        game,
		Website:     website,
		Video:       video,
		Rules:       rules,
		Aboutme:     aboutme,
		Notes:       notes,
		Author:      author,
		Releasedate: &releasedate,
	}, nil
}

func submitForm(game *Game) error {
	var error error

	var message = Message{
		Content:    nil,
		ThreadName: &game.Name,
		Embeds: &[]Embed{
			{
				Color: new(2424603),
				Fields: &[]Field{
					{
						Name:   new("Game/Map Name"),
						Value:  &game.Name,
						Inline: new(true),
					},
					{
						Name:   new("Release date"),
						Value:  new(fmt.Sprintf("<t:%d:D>", game.Releasedate.Unix())),
						Inline: new(true),
					},
					{
						Name:   new("Download/Website Link"),
						Value:  new("Website: " + game.Website),
						Inline: new(true),
					},
					{
						Name:  new("Proposed Categories and Rules"),
						Value: &game.Rules,
					},
					{
						Name:  new("Video of Completed Run"),
						Value: new("Video: " + game.Video),
					},
					{
						Name:  new("Player Info"),
						Value: &game.Aboutme,
					},
					{
						Name:  new("Additional Notes"),
						Value: &game.Notes,
					},
				},
				Author: &Author{
					Name: new("Submitted by " + game.Author),
				},
			},
		},
	}
	var webhookUrl *string = getWebhookUrl(game.Edition)
	if webhookUrl == nil {
		return errors.New("Invalid game edition")
	}

	j, error := json.Marshal(message)
	if error != nil {
		return error
	}
	var buf = bytes.NewBuffer(j)
	discordResponse, error := client.Post(
		*webhookUrl,
		"application/json",
		buf,
	)
	if error != nil {
		return error
	}
	if discordResponse.StatusCode >= 400 {
		body, error := io.ReadAll(discordResponse.Body)

		if error != nil {
			return error
		}

		return errors.New(string(body))
	}

	return nil
}

func index(w http.ResponseWriter, r *http.Request) {
	addSecurityHeaders(w.Header());
	if r.Method == "POST" {
		submit(w, r)
	} else {
		renderTemplate(w, "index.html", &Page{Config: config})
	}
}

func submit(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	checkError := func(err error) bool {
		if err != nil {
			renderTemplate(w, "index.html", &Page{Message: "An error has occured", Config: config})
			return true
		}
		return false
	}
	if checkError(err) {
		logger.Print("Error while parsing game", err)
		return
	}
	game, err := parseGame(r.Form)
	if checkError(err) {
		logger.Print("Error while parsing game", err)
		return
	}
	err = submitForm(game)
	if checkError(err) {
		logger.Print("Error while submitting form", err)
		return
	}
	renderTemplate(w, "index.html", &Page{Message: "Form submitted", Config: config})
}

func main() {
	var err error
	addr, _ := os.LookupEnv("ADDR")
	mux := http.NewServeMux()
	mux.HandleFunc("/", index)

	s := http.Server{
		Handler: mux,
		Addr:    addr,
	}

	err = s.ListenAndServe()
	log.Fatal(err)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
