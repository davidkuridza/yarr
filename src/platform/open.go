package platform

import "fmt"

func Open(input string) error {
	if err := open(input).Run(); err != nil {
		return fmt.Errorf("open: %w", err)
	}
	return nil
}
