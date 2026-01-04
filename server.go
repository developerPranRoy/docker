package main

import (
	"fmt"
	"net/http"
)

func main() {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello Pranto Roy : new developer")
	})
	fmt.Println("Server is running 0n : 8080")
	http.ListenAndServe(":8080", nil)

}
