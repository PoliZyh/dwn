package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	port := flag.String("port", "8080", "Listening port")
	prefix := flag.String("prefix", "/resource/", "URL path prefix")
	dir := flag.String("dir", "/trans/resources", "Local directory to serve")
	flag.Parse()

	info, err := os.Stat(*dir)
	if err != nil {
		log.Fatalf("Directory does not exist or cannot be accessed: %s", *dir)
	}
	if !info.IsDir() {
		log.Fatalf("Path is not a directory: %s", *dir)
	}

	*prefix = "/" + strings.Trim(*prefix, "/") + "/"

	fs := http.FileServer(http.Dir(*dir))
	http.Handle(*prefix, http.StripPrefix(*prefix, fs))

	addr := ":" + *port
	log.Printf("Serving %s on http://localhost%s%s", *dir, addr, *prefix)
	log.Fatal(http.ListenAndServe(addr, nil))
}
