package main

import (
	"fmt"
	"strings"
)

type SpellChecker struct {
	dictionary *Set
}

func NewSpellChecker(words []string) *SpellChecker {
	dictionary := NewSet()
	for _, word := range words {
		dictionary.AddElement(strings.ToLower(word))
	}
	return &SpellChecker{dictionary: dictionary}
}

func (sc *SpellChecker) Check(word string) bool {
	return sc.dictionary.ContainsElement(strings.ToLower(word))
}

func main() {

	var words []string = []string{"Woah", "my", "dude"}
	sc := NewSpellChecker(words)

	word := "Woah"
	word2 := "Nah"
	fmt.Println("Chek for word ", word, sc.Check(word))
	fmt.Println("Chek for word ", word2, sc.Check(word2))

}
