package main

import "fmt"

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("<login> expects only 1 argument")
	}

	userName := cmd.Args[0]

	err := s.cfg.SetUser(userName)
	if err != nil {
		return err
	}

	fmt.Printf("User <%s> has been set!\n", userName)
	return nil
}
