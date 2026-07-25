package batch

import (
	"encoding/csv"
	"fmt"
	"os"
	"sync"

	"github.com/swastik2828/socialcanvas/internal/render"
)

// ProcessCSV reads a CSV and generates images concurrently.
func ProcessCSV(csvPath string, baseConfigPath string) error {
	file, err := os.Open(csvPath)
	if err != nil {
		return fmt.Errorf("could not open batch file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("could not read CSV data: %w", err)
	}

	var wg sync.WaitGroup
	errCh := make(chan error, len(records))

	// Assuming first row is header, start from index 1
	for i, record := range records[1:] {
		wg.Add(1)
		
		go func(idx int, data []string) {
			defer wg.Done()
			
			// Build dynamic options for this specific iteration
			// (In a full implementation, you would dynamically override the YAML config here)
			opts := render.RenderOptions{
				ConfigPath: baseConfigPath,
			}

			if err := render.GenerateImage(opts); err != nil {
				errCh <- fmt.Errorf("failed on row %d: %w", idx, err)
			}
		}(i, record)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		if err != nil {
			return err // Return first encountered error
		}
	}

	return nil
}