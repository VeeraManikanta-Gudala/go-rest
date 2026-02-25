package main

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"rest/internal/api/middlewares"
)

func rootHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("From ehllo route"))
}

func teacherHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("From teachers route"))
}

func studentsHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("From students route"))
}

func execHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("From execs route"))
}

func main() {
	port := ":3000"

	cert := "cert.pem"
	key := "key.pem"

	mux := http.NewServeMux()
	mux.HandleFunc("/", rootHandler)
	mux.HandleFunc("/teachers", teacherHandler)
	mux.HandleFunc("/students", studentsHandler)
	mux.HandleFunc("/execs", execHandler)

	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}
	server := &http.Server{
		Addr:      port,
		Handler:   middlewares.SecurityHeaders(mux),
		TLSConfig: tlsConfig,
	}
	err := server.ListenAndServeTLS(cert, key)
	if err != nil {
		fmt.Println("unable to connect", err)
	}

}
