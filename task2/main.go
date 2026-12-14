package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

func isSeparator(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r)
}

func Tokenize(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), isSeparator)
}

func BuildIndex(titles map[int]string) map[string][]int {
	index := map[string][]int{}

	for id, title := range titles {
		seen := map[string]bool{}
		for _, word := range Tokenize(title) {
			if !seen[word] {
				index[word] = append(index[word], id)
				seen[word] = true
			}
		}
	}

	for _, ids := range index {
		sort.Ints(ids)
	}
	return index
}

func Search(index map[string][]int, query string) []int {
	words := Tokenize(query)

	count := map[int]int{}
	for _, word := range words {
		for _, id := range index[word] {
			count[id]++
		}
	}

	result := []int{}
	for id, c := range count {
		if c == len(words) {
			result = append(result, id)
		}
	}
	sort.Ints(result)
	return result
}

func TopWords(index map[string][]int, n int) []string {
	words := []string{}
	for word := range index {
		words = append(words, word)
	}

	sort.Strings(words)
	sort.SliceStable(words, func(i, j int) bool {
		return len(index[words[i]]) > len(index[words[j]])
	})

	if n > len(words) {
		n = len(words)
	}

	top := []string{}
	for _, word := range words[:n] {
		top = append(top, fmt.Sprintf("%s(%d)", word, len(index[word])))
	}
	return top
}

func main() {
	titles := map[int]string{
		1: "Learning Go: Basics and Beyond",
		2: "Concurrency in Go",
		3: "Web Development with Go and Gin",
		4: "Databases for Go Developers",
		5: "Testing Web Applications",
		6: "Go Concurrency Patterns",
	}
	index := BuildIndex(titles)

	fmt.Println("distinct words:", len(index))
	fmt.Println(`index["go"]:`, index["go"])

	queries := []string{"go concurrency", "WEB", "gin, go!", "rust", "  "}
	for _, q := range queries {
		fmt.Printf("search %q: %v\n", q, Search(index, q))
	}

	fmt.Println("top 4:", TopWords(index, 4))
}
