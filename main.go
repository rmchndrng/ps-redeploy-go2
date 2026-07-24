package main

import ("fmt"; "net/http"; "log")

func main() {
	const ver = "v1"
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintf(w, "ps-redeploy-go2 %s\n", ver) })
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200); fmt.Fprint(w, "ok") })
	log.Println("ps-redeploy-go2 listening :8080", ver)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
