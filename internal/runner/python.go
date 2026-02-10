package runner

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"krkn-go-integration-demo/internal/model"
)

// RunPythonScript executes the python script with the given query
func RunPythonScript(query string, debug bool) (*model.Result, error) {
	// Locate the script. Assuming it's in a "scripts" directory relative to where we run,
	// or we can look for it relative to the executable for a more robust solution.
	// For this demo, let's assume valid workdir or look in "scripts/mock_service.py"

	// We try to find the script in the current directory or ../scripts if running from cmd
	scriptPath := "scripts/mock_service.py"
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		// Fallback or better path resolution could go here
		// For development, we often run from root so scripts/mock_service.py is correct
		return nil, fmt.Errorf("script not found at %s", scriptPath)
	}

	cmd := exec.Command("python3", scriptPath, query)

	// If debug is on, we might want to capture stderr to print it
	// For this demo, strictly capturing stdout for JSON
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("python script failed: %s, stderr: %s", err, string(exitErr.Stderr))
		}
		return nil, fmt.Errorf("failed to execute python script: %w", err)
	}

	if debug {
		fmt.Printf("DEBUG: Raw output from python: %s\n", string(output))
	}

	var result model.Result
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, fmt.Errorf("failed to parse json output: %w", err)
	}

	return &result, nil
}
