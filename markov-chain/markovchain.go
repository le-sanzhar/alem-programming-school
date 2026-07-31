package main

import (
	"math/rand"
	"strings"
)

type MarkovChain struct {
	chain      map[string][]string
	PrefixSize int
}

// Constructor for creating a new Markov Chain
func NewMarkovChain(PrefixSize int) *MarkovChain {
	return &MarkovChain{
		chain:      make(map[string][]string),
		PrefixSize: PrefixSize,
	}
}

// Create Markov Chain from a list of words
func (p *MarkovChain) CreateChain(words []string) {
	for i := 0; i <= len(words)-p.PrefixSize; i++ {
		prefix := strings.Join(words[i:i+p.PrefixSize], " ")

		// Only create a suffix if there are words left after the prefix
		if i+p.PrefixSize < len(words) {
			suffix := words[i+p.PrefixSize]
			p.chain[prefix] = append(p.chain[prefix], suffix)
		}
	}
}

func (p *MarkovChain) Generate(StartingPrefix string, MaxWords int, r *rand.Rand) ([]string, error) {
	result := strings.Split(StartingPrefix, " ")

	// If only one word is requested, return the first word of the prefix
	if MaxWords == 1 {
		return result[:1], nil
	}

	CurrentPrefix := StartingPrefix

	for len(result) < MaxWords {
		RandChoice, exists := p.chain[CurrentPrefix]
		if !exists || len(RandChoice) == 0 {
			// Stop generation if no suffix exists for the current prefix
			break
		}

		// Choose a random suffix
		NextWord := RandChoice[r.Intn(len(RandChoice))]
		result = append(result, NextWord)

		// Update the current prefix
		if len(result) >= p.PrefixSize {
			CurrentPrefix = strings.Join(result[len(result)-p.PrefixSize:], " ")
		}
	}

	return result, nil
}
