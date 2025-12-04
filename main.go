package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Names      []string   `json:"names"`
	Exclusions [][]string `json:"exclusions"`
}

func contains(items []string, item string) bool {
	for _, i := range items {
		if i == item {
			return true
		}
	}
	return false
}

func removeItem(items []string, item string) []string {
	filtered := []string{}
	for _, i := range items {
		if i != item {
			filtered = append(filtered, i)
		}
	}
	return filtered
}

func (c *Config) GetNameOptions(name string) ([]string, []string) {
	exclusions := []string{}

	for _, group := range c.Exclusions {
		if contains(group, name) {
			exclusions = append(exclusions, removeItem(group, name)...)
		}
	}

	options := []string{}
	for _, nameOpt := range c.Names {
		if !contains(exclusions, nameOpt) && nameOpt != name {
			options = append(options, nameOpt)
		}
	}

	return exclusions, options
}

func (c *Config) CanAssign(giver string, receiver string, assignments map[string]string, used map[string]bool) bool {
	if used[receiver] {
		return false
	}

	for _, group := range c.Exclusions {
		if contains(group, giver) && contains(group, receiver) {
			return false
		}
	}

	return true
}

func (c *Config) Backtrack(index int, assignments map[string]string, used map[string]bool) bool {
	// If true, we've assigned everyone
	if index == len(c.Names) {
		return true
	}

	// Get exclusions for the current name
	giver := c.Names[index]
	_, options := c.GetNameOptions(giver)

	for _, receiver := range options {
		// Try each option for the current name
		if c.CanAssign(giver, receiver, assignments, used) {
			assignments[giver] = receiver
			used[receiver] = true

			// Move onto the next name...
			if c.Backtrack(index+1, assignments, used) {
				return true
			}

			// If the next name has no options, we need to undo the assignment for the current name and try the next option
			delete(assignments, giver)
			delete(used, receiver)
		}
	}

	return false
}

func main() {
	data, err := os.ReadFile("config.json")
	if err != nil {
		panic(err)
	}

	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		panic(err)
	}

	for _, name := range config.Names {
		exclusions, options := config.GetNameOptions(name)
		fmt.Printf("%s: CANNOT have: %s CAN have: %s\n", name, strings.Join(exclusions, ", "), strings.Join(options, ", "))
	}

	fmt.Printf("\nAssigning names...\n\n")

	assignments := make(map[string]string)
	used := make(map[string]bool)

	if config.Backtrack(0, assignments, used) {
		fmt.Println("Successfully assigned all names:")
		for _, giver := range config.Names {
			fmt.Printf("%s -> %s\n", giver, assignments[giver])
		}
	} else {
		fmt.Println("Could not find a valid assignment with the given constraints")
	}
}
