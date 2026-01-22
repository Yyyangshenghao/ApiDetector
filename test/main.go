package main

import (
	"fmt"
	"html/template"
	"net/http"
)

var htmlTemplate = `
<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>TEST</title></head>
<body>
<h1>Hello</h1>
</body>
</html>
`

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t := template.Must(template.New("index").Parse(htmlTemplate))
		t.Execute(w, nil)
	})

	fmt.Println("Running at http://localhost:9527")
	http.ListenAndServe(":9527", nil)
}
