package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

// private struct, we ccan keep the field names publilc and the struct name private
type user struct {
	Name string `json:"name"`
	Age  string `json:"age"`
	City string `json:"city"`
}

func server() {
	port := ":3001"

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello root route"))
		fmt.Println("This is from root route")
	})
	http.HandleFunc("/teachers/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(r.Method)
		switch r.Method {
		case http.MethodGet:
			w.Write([]byte("Hello GET method"))
			fmt.Println("Get method on teachers route")
			// path params are not directly supported in net/http package we have to parse the url path to get the params
			fmt.Println(r.URL.Path)
			path := strings.TrimPrefix(r.URL.Path, "/teachers/")
			userID := strings.TrimSuffix(path, "/")
			fmt.Println("the user id is : ", userID)

			// Query params
			fmt.Println("Query params: ", r.URL.Query())
			qureyparams := r.URL.Query()
			name := qureyparams.Get("name")
			fmt.Println("name: ", name)
		case http.MethodPost:
			w.Write([]byte("Post method"))
			fmt.Println("post method on teachers route")

			// parse the form data to make it usable necessary for x-www-form-urlencoded

			err := r.ParseForm()
			if err != nil {
				http.Error(w, "error parsing form", http.StatusBadRequest)
				return
			}
			fmt.Println("Fiorm", r.Form)

			// preparing response data

			response := make(map[string]interface{})
			for k, v := range r.Form {
				response[k] = v
			}
			fmt.Println("processed response map :", response)

			// RAW json body:

			body, err := io.ReadAll(r.Body)

			if err != nil {
				return
			}
			defer r.Body.Close()
			fmt.Println("RAW body", body)
			fmt.Println("raw body ; ", string(body))

			// if we expect json data we should unmasrshal it intp a userstrunct and then we can use it
			var userInstance user
			err = json.Unmarshal(body, &userInstance)
			if err != nil {
				return
			}
			fmt.Println(userInstance.Name)

			// when we dont use userstruct &&  preparijng resposnse data
			response1 := make(map[string]interface{})
			for k, v := range r.Form {
				response1[k] = v[0]
			}
			err = json.Unmarshal(body, &response1)
			if err != nil {
				fmt.Println("Error unmarshaling JSON:", err)
			}
			fmt.Println("unmrshaled json into map response map :", response1)
			// accessing request details

			fmt.Println("body:", r.Body)
			fmt.Println("form", r.Form)
			fmt.Println("header:", r.Header)
			fmt.Println("method:", r.Method)
			fmt.Println("context", r.Context())
			fmt.Println("host:", r.Host)
			fmt.Println("context length", r.ContentLength)
			fmt.Println("Proto:", r.Proto)
			fmt.Println("REmote addr", r.RemoteAddr)
			fmt.Println("requestUri: ", r.RequestURI)
			fmt.Println("trailers", r.Trailer)
			fmt.Println("TLS: ", r.TLS)
			fmt.Println("Transer Encoding", r.TransferEncoding)
			fmt.Println("URL: ", r.URL)

		case http.MethodPut:
			w.Write([]byte("PUT method "))
			fmt.Println("PUT mehtod on teachers route")
		case http.MethodPatch:
			w.Write([]byte("Patch method "))
			fmt.Println("Patch mehtod on teachers route")
		case http.MethodDelete:
			w.Write([]byte("Delete method "))
			fmt.Println("Delete mehtod on teachers route")
		default:
			w.Write([]byte("From teachers route"))
			fmt.Println("From teachers route")

		}
	})
	http.HandleFunc("/students", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("This is students route"))
		fmt.Println("THis is from students route")
	})
	http.HandleFunc("/execs", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("This is execs route"))
		fmt.Println("THis is from execs route")
	})
	fmt.Println("server is running on port: ", port)

	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalln("error starting server", err)

	}
}
