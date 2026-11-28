package main

import (
	"encoding/json"
	"errors"
	"os"
	"sort"
	"strings"
	"time"
)

type Note struct {
	ID      int       `json:"id"`
	Title   string    `json:"title"`
	Tags    []string  `json:"tags"`
	Created time.Time `json:"created"`
}

type Store struct {
	path  string
	Notes []Note
}

func Open(path string) (*Store, error) {
	s := &Store{path: path}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	return s, json.Unmarshal(data, &s.Notes)
}

func (s *Store) Save() error {
	data, err := json.MarshalIndent(s.Notes, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

func (s *Store) Add(title string, tags []string) Note {
	id := 1
	for _, n := range s.Notes {
		if n.ID >= id {
			id = n.ID + 1
		}
	}
	n := Note{ID: id, Title: title, Tags: tags, Created: time.Now()}
	s.Notes = append(s.Notes, n)
	return n
}

func (s *Store) Delete(id int) bool {
	for i, n := range s.Notes {
		if n.ID == id {
			s.Notes = append(s.Notes[:i], s.Notes[i+1:]...)
			return true
		}
	}
	return false
}

func (s *Store) WithTag(tag string) []Note {
	var out []Note
	for _, n := range s.Notes {
		for _, t := range n.Tags {
			if strings.EqualFold(t, tag) {
				out = append(out, n)
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
