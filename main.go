package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: notes add TITLE [tag,tag] | list [tag] | rm ID")
		return
	}
	s, err := Open("notes.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	switch os.Args[1] {
	case "add":
		var tags []string
		if len(os.Args) > 3 {
			tags = strings.Split(os.Args[3], ",")
		}
		n := s.Add(os.Args[2], tags)
		fmt.Println("added", n.ID)
	case "list":
		list := s.Notes
		if len(os.Args) > 2 {
			list = s.WithTag(os.Args[2])
		}
		for _, n := range list {
			fmt.Printf("%d. %s %v\n", n.ID, n.Title, n.Tags)
		}
	case "rm":
		id, _ := strconv.Atoi(os.Args[2])
		if !s.Delete(id) {
			fmt.Println("no such note")
		}
	}
	s.Save()
}
