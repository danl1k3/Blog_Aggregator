package main

import (
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("Error, you must specify username!")
	}
	err := s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return fmt.Errorf("Error setting the User")
	}
	fmt.Printf("Username has set to %s\n", cmd.args[0])
	return nil
}
