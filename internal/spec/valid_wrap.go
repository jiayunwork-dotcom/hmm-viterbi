package spec

import "fmt"

func flattenSpecErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("model rejected")
}
