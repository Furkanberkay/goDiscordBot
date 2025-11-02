package main

import (
	"log"
	"os"
)

func main() {

	outfile, err := os.Create("RSSParser.go")
	if err != nil {
		log.Fatal("dosya acilamadi", err)
	}

	defer func() {
		if cerr := outfile.Close(); cerr != nil {
			log.Printf("kapatılırken hata : %v", cerr)
		}
	}()
	l := log.New(outfile, "", log.LstdFlags|log.Lshortfile)
	l.Println("log pipeline up")

}
