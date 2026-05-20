package main

// ReadFirstLine opens the file at path, returns the first line (without the
// trailing newline). Use defer to close the file. Wrap any error with
// fmt.Errorf("read first line: %w", err).
func ReadFirstLine(path string) (string, error) {
	// TODO: os.Open + defer Close + bufio.Scanner
	return "", nil
}
