package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	dir := "."
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	files := 0
	totalLines := 0
	blankLines := 0
	commentLines := 0
	codeLines := 0
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		ext := filepath.Ext(path)
		if ext != ".go" && ext != ".py" && ext != ".js" {
			return nil
		}
		files++
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			totalLines++
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				blankLines++
			} else if strings.HasPrefix(line, "//") || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "/*") {
				commentLines++
			} else {
				codeLines++
			}
		}
		return nil
	})
	fmt.Println("Code Metrics")
	fmt.Println("============")
	fmt.Printf("Files:        %d\n", files)
	fmt.Printf("Total lines:  %d\n", totalLines)
	fmt.Printf("Code lines:   %d\n", codeLines)
	fmt.Printf("Comments:     %d\n", commentLines)
	fmt.Printf("Blank lines:  %d\n", blankLines)
	if totalLines > 0 {
		fmt.Printf("Comment ratio: %.1f%%\n", float64(commentLines)/float64(totalLines)*100)
	}
}