package main

import (
	"html/template"
	"log"
	"net/http"

	"github.com/kakakikikeke/random-podcast/config"
	"github.com/kakakikikeke/random-podcast/external"
	"github.com/kakakikikeke/random-podcast/handler"
	"github.com/kakakikikeke/random-podcast/repository"
	"github.com/kakakikikeke/random-podcast/service"
)

func main() {
	// Load configuration
	cfg := config.NewConfig()

	ipClient := &http.Client{Timeout: cfg.HTTPClientTimeout}
	if outboundIP, err := external.FetchOutboundIPv4(ipClient); err != nil {
		log.Printf("Unable to determine outbound IPv4 address: %v", err)
	} else {
		log.Printf("Outbound IPv4 address: %s", outboundIP)
	}

	// Initialize template
	indexTmpl, err := template.ParseFiles("index.html")
	if err != nil {
		log.Fatalf("failed to parse index.html: %v", err)
	}

	// Initialize layers
	repo := repository.NewPodcastRepository(cfg.FeedURL)
	svc := service.NewPodcastService(repo)
	podcastHandler := handler.NewPodcastHandler(svc, indexTmpl)

	// Static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	http.Handle("/favicon.ico", http.FileServer(http.Dir("static")))
	http.Handle("/podcast_icon.png", http.FileServer(http.Dir("static")))

	// Main handler
	http.Handle("/", podcastHandler)

	log.Printf("Listening on %s...", cfg.Port)
	// App Engine terminates TLS at the platform edge.
	// nosemgrep: go.lang.security.audit.net.use-tls.use-tls
	log.Fatal(http.ListenAndServe(cfg.Port, nil))
}
