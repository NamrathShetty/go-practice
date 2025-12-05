package main

import (
	"bytes"
	"io"
	"net/http"
)

func main() {
	rawMsg := []byte("rawbyte")
	handleRawBytes(bytes.NewReader(rawMsg))
}

func handleFoo(w http.ResponseWriter, r *http.Request) {
	handleRawBytes(r.Body)
}

func handleRawBytes(r io.Reader) {
	http.Post("http://foo.com", "foo", r)
	http.NewRequest("GET", "http://foo.com", r)
}
