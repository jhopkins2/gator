package main

import (
	"fmt"
	"os"
	"github.com/jhopkins2/gator/internal/config"
)

type state struct{
	cfg *config.Config
}

func main() {
	
	configuration, readErr := config.Read()
	if readErr != nil{
		fmt.Printf("%v\n", readErr)
	}

	s := state{
		cfg: &configuration,
	}


	coms := commands{
		cmdMap: make(map[string]func(*state, command) error),
	}

	coms.register("login", handlerLogin)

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
