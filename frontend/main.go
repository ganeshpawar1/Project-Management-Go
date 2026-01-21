package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func main() {
	// Target Backend URL
	target := "http://localhost:8080"
	backendURL, err := url.Parse(target)
	if err != nil {
		log.Fatal(err)
	}

	// Create Proxy
	proxy := httputil.NewSingleHostReverseProxy(backendURL)

	// Serve Static Files (HTML, CAD, JS)
	fs := http.FileServer(http.Dir("./"))

	// Custom Handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Check if it's an API call
		if len(r.URL.Path) >= 9 && r.URL.Path[:9] == "/projects" {
			// Forward to backend
			// Note: The backend expects /projects, so we keep the path as is.
			// NewSingleHostReverseProxy updates the Scheme and Host, keeps path.
			proxy.ServeHTTP(w, r)
			return
		}
		
		// Otherwise serve static file
		fs.ServeHTTP(w, r)
	})

	log.Println("Frontend server running on http://localhost:3000")
	log.Println("Ensure your backend is running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
