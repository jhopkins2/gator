package main

import (
	"fmt"
	"os"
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
		fmt.Printf("%v\n", readErr)
	}

	dbURL := configuration.DatabaseURL
	db, dbErr := sql.Open("postgres", dbURL)
	if dbErr != nil {
		fmt.Printf("%v\n", dbErr)
		os.Exit(1)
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

	if len(os.Args) < 2 {
		fmt.Println("Argument Error: Too few arguments were provided.")
		os.Exit(1)
	}

	comName := os.Args[1]
	comArgs := os.Args[2:]

	com := command{
		name: comName,
		args: comArgs,
	}

	comsErr := coms.run(&s, com)
	if comsErr != nil {
		fmt.Printf("%v\n", comsErr)
		os.Exit(1)
	}

	return
}
