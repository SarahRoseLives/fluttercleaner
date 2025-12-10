package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	// Get the current working directory
	root, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error getting current directory: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Searching for Flutter projects in: %s\n", root)
	fmt.Println("---------------------------------------------------------")

	// Walk through the file system
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			// If we can't access a path, just skip it and log the error
			fmt.Printf("Prevented panic by handling failure accessing a path %q: %v\n", path, err)
			return filepath.SkipDir
		}

		// Optimization: Skip hidden folders like .git, .idea, .vscode to speed up search
		if d.IsDir() && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}

		// check if the file is named "pubspec.yaml"
		if !d.IsDir() && d.Name() == "pubspec.yaml" {
			// We found a project!
			projectDir := filepath.Dir(path)
			cleanFlutterProject(projectDir)
		}

		return nil
	})

	if err != nil {
		fmt.Printf("Error walking the path: %v\n", err)
	}

	fmt.Println("---------------------------------------------------------")
	fmt.Println("Done.")
}

func cleanFlutterProject(dir string) {
	fmt.Printf("Found project at: %s\n", dir)
	fmt.Print("  > Running 'flutter clean'... ")

	// Create the command
	cmd := exec.Command("flutter", "clean")

	// Set the execution directory to the folder containing pubspec.yaml
	cmd.Dir = dir

	// Capture output
	output, err := cmd.CombinedOutput()

	if err != nil {
		fmt.Printf("FAILED\n")
		fmt.Printf("    Error: %v\n", err)
		// Fix: We now explicitly use the 'output' variable here
		fmt.Printf("    Details: %s\n", string(output))
	} else {
		fmt.Printf("SUCCESS\n")
	}
}