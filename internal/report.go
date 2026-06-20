package internal

import (
	"encoding/json"
	"os"
	"sort"
)

func WriteJSONReport(pages map[string]PageData, filename string) error {
	keys := make([]string, 0, len(pages))

	for k := range pages {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	pagesSlice := make([]PageData, 0)

	for _, key := range keys {
		pagesSlice = append(pagesSlice, pages[key])
	}

	data, err := json.MarshalIndent(pagesSlice, "", " ")

	if err != nil {
		return err
	}

	err = os.WriteFile(filename, data, 0644)

	if err != nil {
		return err
	}

	return nil
}
