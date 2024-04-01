package main
import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)
// ASCIIArt represents a block of ASCII art as a slice of strings.
type ASCIIArt []string
// readASCIIArtFile reads an ASCII art file and returns a slice of ASCIIArt,
// where each ASCIIArt represents a block of ASCII art in the file.
//oiuy
func readASCIIArtFile(filename string) ([]ASCIIArt, error) {
	file, err := os.Open(filename) // Open the specified file for reading
	if err != nil {
		return nil, err // If there's an error, return nil and the error
	}
	defer file.Close() // Close the file when we're done with it (even if there's an error)
	var arts []ASCIIArt               // Create a slice to store ASCIIArt blocks
	var currentArt ASCIIArt           // Create a variable to store the current ASCIIArt block being read
	scanner := bufio.NewScanner(file) // Create a scanner to read lines from the file
	for scanner.Scan() { // Iterate through each line in the file
		line := scanner.Text() // Read the current line
		if line == "" {        // If the line is empty, it's considered a separator between ASCIIArt blocks
			if len(currentArt) > 0 {
				arts = append(arts, currentArt) // Add the completed ASCIIArt block to the arts slice
				currentArt = ASCIIArt{}         // Reset currentArt for the next block
			}
		} else {
			currentArt = append(currentArt, line) // Add the line to the current ASCIIArt block
		}
	}
	if len(currentArt) > 0 {
		arts = append(arts, currentArt) // Add the last ASCIIArt block if it's not empty
	}
	return arts, scanner.Err() // Return the slice of ASCIIArt blocks and any scanner error
}
// PrintASCIIArt prints the given text in ASCII art style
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
func main() {
	reader := bufio.NewReader(os.Stdin)
	var bannerName, userText string
	var err error
	if len(os.Args) == 2 || len(os.Args) == 3 {
		if len(os.Args) == 2 {
			userText = os.Args[1]
			bannerName = "standard"
		} else { // len(os.Args) == 3
			userText = os.Args[1]
			bannerName = os.Args[2]
		}
		if textType(userText) == "false" {
			fmt.Println("Error: Invalid Input")
			return
		}
	} else {
		// Handle input from stdin
		fmt.Print("please write the text you want printed:")
		userText, err = reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Println("\nexiting..")
				return
			}
			fmt.Println("Error reading input:", err)
			return
		}
		userText = strings.TrimSpace(userText) // Remove newline character
		if textType(userText) == "false" {
			fmt.Println("Error: Invalid Input")
			return
		}
		fmt.Print("choose standard, shadow, or thinkertoy:")
		inputBannerName, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Println("\nexiting..")
				return
			}
			fmt.Println("Error reading input:", err)
			return
		}
		inputBannerName = strings.TrimSpace(inputBannerName)
		if inputBannerName != "standard" && inputBannerName != "shadow" && inputBannerName != "thinkertoy" && inputBannerName != "" {
			fmt.Println("\nthe allowed fonts are: standard, shadow, and thinkertoy.")
			return
		} else if inputBannerName == "" {
			bannerName = "standard" // Default to "standard" if no input is provided
		} else {
			bannerName = inputBannerName // Use the provided name otherwise
		}
	}
	// Proceed with reading the ASCII art file and printing the art
	fileName := bannerName + ".txt"
	arts, err := readASCIIArtFile(fileName)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	if userText == "" {
		return
	}
	PrintASCIIArt(arts, userText)
}
func textType(userText string) string {
	match, _ := regexp.MatchString(`^[A-Za-z0-9 \{\}\|\~\[\]\\^_ ':;<>?=!@#",\$%&'\(\)\*\+,\-./\\n]+$`, userText)
	if match {
		return "true"
	}
	return "false"
}
