package main

import (
	"github.com/danl1k3/blog_gator/internal/config"
	"log"
	"os"
	"database/sql"
	"github.com/danl1k3/blog_gator/internal/database"

)

import _ "github.com/lib/pq"

type state struct {
	cfg *config.Config
	db *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}
	
	// Create and Update config
	s := state{}
	s.cfg = &cfg
	
	dbURL := cfg.DbURL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("SqlOpen crashed: %v", err)
	}
	s.db = database.New(db)

	cmds := commands{map[string]func(*state, command) error{}}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))
	if len(os.Args) < 2 {
		log.Fatal("Must specify aruments")

	}
	err = cmds.run(&s, command{name: os.Args[1], args: os.Args[2:]})
	if err != nil {
		log.Fatal(err) 
	}
}
