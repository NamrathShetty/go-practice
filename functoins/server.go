package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type TransformFunc func(string) string

type Server struct {
	filenameTransformFunc TransformFunc
}

func (s *Server) handleRequest(filename string) error {
	newFilename := s.filenameTransformFunc(filename)
	fmt.Println("new filename", newFilename)
	return nil
}

func hashFilename(filename string) string {
	hash := sha256.Sum256([]byte(filename))
	newFilename := hex.EncodeToString(hash[:])
	return newFilename
}

func GGPrefixFilename(filename string) string {
	return "GG_" + filename
}

func prefixFilename(prefix string) TransformFunc {
	return func(filename string) string {
		return prefix + filename
	}
}

func main() {
	s := &Server{
		// filenameTransformFunc: GGPrefixFilename,
		// filenameTransformFunc: hashFilename,
		filenameTransformFunc: prefixFilename("BOB"),
	}

	s.handleRequest("cool_file.jpg")

	var x []int = []int{1, 2, 3}
	fmt.Println(x)

	var thumdsUp rune = '\U0001F44D'
	fmt.Printf("%c\n", thumdsUp)
}
