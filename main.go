package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	destFlag := flag.String("dest", "", "The target directory to extract the skill into. Defaults to ~/.agents/skills/<skill-identifier>")
	toolFlag := flag.String("tool", "", "Automatically sets the destination to ~/.<tool>/skills/<skill-identifier>")
	printFlag := flag.Bool("print", false, "Print the SKILL.md contents instead of extracting")
	
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: lobehub-dl [options] <url>\n\nOptions:\n")
		fmt.Fprintf(os.Stderr, "  --dest string\n        The target directory to extract the skill into. Defaults to ~/.agents/skills/<skill-identifier>\n")
		fmt.Fprintf(os.Stderr, "  --tool string\n        Automatically sets the destination to ~/.<tool>/skills/<skill-identifier>\n")
		fmt.Fprintf(os.Stderr, "  --print\n        Print the SKILL.md contents instead of extracting to disk\n")
		fmt.Fprintf(os.Stderr, "  --help\n        Show this help message\n")
	}

	flag.Parse()

	args := flag.Args()
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "Error: Missing URL.")
		flag.Usage()
		os.Exit(1)
	}

	input := args[0]
	identifier := ExtractIdentifier(input)

	if identifier == "" {
		fmt.Fprintln(os.Stderr, "Error: Could not extract skill identifier from input.")
		os.Exit(1)
	}

	dest, err := ResolveDestination(*destFlag, *toolFlag, identifier)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving destination: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Downloading skill: %s\n", identifier)
	data, err := DownloadSkill(identifier)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error downloading skill: %v\n", err)
		os.Exit(1)
	}

	if *printFlag {
		if err := PrintSkillContent(data); err != nil {
			fmt.Fprintf(os.Stderr, "Error printing skill: %v\n", err)
			os.Exit(1)
		}
		return
	}

	fmt.Printf("Extracting to: %s\n", dest)
	if err := os.MkdirAll(string(dest), os.ModePerm); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating destination directory: %v\n", err)
		os.Exit(1)
	}

	if err := ExtractRelevantFiles(data, dest); err != nil {
		fmt.Fprintf(os.Stderr, "Error extracting files: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Done!")
}
