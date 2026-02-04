package main 

import (
	"fmt"
)

// basic rules for the wordle's positions of the letters: 4 of them 
type Rules struct {
	Length [5]int 
	AbsentLetters []string
	PresentLetters []string 
	CorrectLetters []string
}
//filtering out the words that do not fully concede the rules, and store the words that would be suitable 
func FilterWords (r Rules, words []string) []string{
	var filteredWords []string
	if len(words) > 5{
		err := fmt.Errorf("The word presented is outta range of 5 letters")
		fmt.Println(err) 
	}
	for _, word := range words{
		if word[0] == r.CorrectLetters[0]{
			filteredWords = append(filteredWords, word) }
	}
	for _, word := range words{
		if word[0] == r.AbsentLetters[0]{
			filteredWords = delete(filteredWords, word)
		}
	for _, word := range words{
		if word[0] == r.PresentLetter[0]{
			filteredWords = append(filteredWords, word)
		}
	}
	} 
	return filteredWords
}
//updating the filter with the new letters 

//API body 
type callApi struct {
	"slot": []int{},
	"guess": []string{},
	"result": []bool{},
}


//func main where the main logic 
func main (fw filterWords) []string{
	var finalWord []string 
	attempt := 0 
	for range word, attempt < 6, attempt++{
		finalWord make(map[int]string)
		for _, letter := range word{
			finalWord[attempt] = letter
		}
	}
}
//returning the final word (letters)
func returnFinalWord (FinalWord map[int]string) string{
	fmt.Println("The letters presented would form up the word: " finalWord)
}