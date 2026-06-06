package reader

import (
	"os"
)

// reads the  file and  returns the  byte

func FileReader(fileName string) ([]byte, error) {
	data, err := os.ReadFile(fileName)

	if err != nil {

		return nil, err
	}
	return data, err
}
