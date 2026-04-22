package main

import "strings"

type Set struct {
	elements map[interface{}]bool
}

func NewSet() *Set {
	return &Set{elements: make(map[interface{}]bool)}
}

func (s *Set) AddElement(element interface{}) {
	s.elements[element] = true
}

func (s *Set) DeleteElement(element interface{}) {
	delete(s.elements, element)
}

func (s *Set) ContainsElement(element interface{}) bool {
	_, exists := s.elements[element]
	return exists
}

func (s *Set) Union(other *Set) *Set {
	unionSet := NewSet()
	for element := range s.elements {
		unionSet.AddElement(element)
	}
	for element := range other.elements {
		unionSet.AddElement(element)
	}
	return unionSet
}

func (s *Set) Intersect(other *Set) *Set {
	intersectSet := NewSet()
	for element := range s.elements {
		if other.ContainsElement(element) {
			intersectSet.AddElement(element)
		}
	}
	return intersectSet
}

func (s *Set) Size() int {
	return len(s.elements)
}
func (s *Set) Clear() {
	s.elements = make(map[interface{}]bool)
}
func (s *Set) IsEmpty() bool {
	return len(s.elements) == 0
}
func (s *Set) ToSlice() []interface{} {
	slice := make([]interface{}, 0,
		len(s.elements))
	for element := range s.elements {
		slice = append(slice, element)
	}
	return slice
}

func RemoveDuplicates(slice []int) []interface{} {
	set := NewSet()
	for _, item := range slice {
		set.AddElement(item)
	}
	dat := set.ToSlice()
	return dat
}

func UniqueWords(text string) []string {
	words := strings.Fields(text)
	set := NewSet()
	for _, word := range words {
		set.AddElement(word)
	}
	uniqueWords := set.ToSlice()
	result := make([]string, len(uniqueWords))
	for i, word := range uniqueWords {
		result[i] = word.(string)
	}
	return result
}
