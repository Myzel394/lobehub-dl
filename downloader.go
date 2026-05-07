package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ExtractIdentifier extracts the skill identifier from a full LobeHub URL or returns it as is if it's already an identifier.
func ExtractIdentifier(input string) string {
	input = strings.TrimSpace(input)
	
	// Example: https://lobehub.com/skills/identifier or https://lobehub.com/en/skills/identifier
	// Strip trailing slash if present
	input = strings.TrimSuffix(input, "/")
	
	if strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://") {
		parts := strings.Split(input, "/")
		return parts[len(parts)-1]
	}
	return input
}

// DownloadSkill downloads the zip file for the given identifier into a byte slice.
func DownloadSkill(identifier string) ([]byte, error) {
	url := fmt.Sprintf("https://market.lobehub.com/api/v1/skills/%s/download", identifier)
	
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to make request to %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code %d from %s", resp.StatusCode, url)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return data, nil
}
