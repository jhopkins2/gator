package main

import (
	"errors"
	"os"
	"log"
	_ "github.com/lib/pq"
	"database/sql"
	"github.com/jhopkins2/gator/internal/config"
	"github.com/jhopkins2/gator/internal/database"
)

type state struct{
	cfg *config.Config
	db *database.Queries
}

func main() {

	configuration, readErr := config.Read()
	if readErr != nil{
		log.Fatal(readErr)
	}

	dbURL := configuration.DatabaseURL
	db, dbErr := sql.Open("postgres", dbURL)
	if dbErr != nil {
		log.Fatal(dbErr)
	}

	defer db.Close()

	s := state{
		cfg: &configuration,
		db: database.New(db),
	}


	coms := commands{
		cmdMap: make(map[string]func(*state, command) error),
	}

	coms.register("login", handlerLogin)
	coms.register("register", handlerRegister)
	coms.register("reset", handlerReset)
	coms.register("users", handlerGetUsers)
	coms.register("agg", handlerFetchRSSFeeds)
	coms.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	coms.register("feeds", handlerListFeeds)
	coms.register("follow", middlewareLoggedIn(handlerFollow))
	coms.register("following", middlewareLoggedIn(handlerFollowing))
	coms.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	coms.register("browse", middlewareLoggedIn(handlerBrowse))

	if len(os.Args) < 2 {
		err := errors.New("Argument Error: Too few arguments were provided.")
		log.Fatal(err)
	}

	comName := os.Args[1]
	comArgs := os.Args[2:]

	com := command{
		name: comName,
		args: comArgs,
	}

	comsErr := coms.run(&s, com)
	if comsErr != nil {
		log.Fatal(comsErr)
	}
}
