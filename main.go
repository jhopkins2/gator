package main

import (
	"fmt"
	"github.com/jhopkins2/gator/internal/config"
)

func main() {
	
	cfg, readErr := config.Read()
	if readErr != nil{
		fmt.Printf("%v\n", readErr)
	}

	setErr := cfg.SetUser("lane")
	if setErr != nil {
		fmt.Printf("%v\n", setErr)
	}

	cfg, readErr = config.Read()
	if readErr != nil {
		fmt.Printf("%v\n", readErr)
	}

	fmt.Println(cfg.DatabaseURL)
	fmt.Println(cfg.CurrentUserName)

}
