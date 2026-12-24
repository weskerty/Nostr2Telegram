package main

import (
	"errors"
	"flag"
	"log"
	"os"
)

func main() {
	log.SetFlags(0)
	c, err := leerConf(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	p, err := nuevoPuente(c)
	if err != nil {
		log.Fatal(err)
	}
	p.correr()
}
