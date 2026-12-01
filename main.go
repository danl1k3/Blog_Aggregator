package main

import (
	"github.com/danl1k3/blog_gator/internal/config"
	"log"
	"os"
)

type state struct {
	cfg *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}
	
	// Create and Update config
	s := state{}
	s.cfg = &cfg

	cmds := commands{map[string]func(*state, command) error{}}
	cmds.register("login", handlerLogin)
	if len(os.Args) < 2 {
		log.Fatal("Must specify arguments")

	}
	err = cmds.run(&s, command{name: os.Args[1], args: os.Args[2:]})
	if err != nil {
		log.Fatal(err) 
	}
}
