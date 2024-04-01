package funcs

import (
    "fmt"
    "strings"
)

// PrintASCIIArt prints the given text in ASCII art style, handling newlines properly.
func PrintASCIIArt(arts []ASCIIArt, text string) {
    textLines := strings.Split(text, "\\n") // Split the text into lines based on "\n".
    prevstr := ""
    for _, lineText := range textLines {
        if lineText == "" {
            if prevstr != "" {
                fmt.Println()
            }
        }
    }
    for _, lineText := range textLines {
        if lineText == "" {
            fmt.Println()
            continue
        }

        for line := 0; line < len(arts[0]); line++ { // Iterate over each line of ASCII art.
            for _, char := range lineText { // Iterate over each character in the lineText.
                if char >= 32 && char <= 126 { // Check if the character is in the printable ASCII range.
                    artIndex := char - 32           // Calculate the index of the character in the arts slice.
                    fmt.Print(arts[artIndex][line]) // Print the ASCII art line corresponding to the character.
                } else {
                    fmt.Print(strings.Repeat(" ", len(arts[0][line]))) // Print spaces for non-printable characters.
                }
            }
            fmt.Println() // Move to the next line after printing all characters in the current line of ASCII art.
        }
        prevstr = lineText
    }
}