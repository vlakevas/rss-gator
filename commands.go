package main

import (
	"fmt"
	"sort"
)

type command struct {
	Name string
	Args []string
}

type commands struct {
	registeredCommands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	fct, ok := c.registeredCommands[cmd.Name]
	if !ok {
		return fmt.Errorf("unknown command %q", cmd.Name)
	}
	return fct(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.registeredCommands[name] = f
}

// names returns the registered command names in alphabetical order.
func (c *commands) names() []string {
	names := make([]string, 0, len(c.registeredCommands))
	for name := range c.registeredCommands {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
