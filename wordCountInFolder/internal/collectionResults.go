package internal

import "github.com/nemolucky/ConcurrencyPatterns/wordCountInFolder/domain"

const TOTAL = "TOTAL"

func CollectResults(entries <-chan *domain.Entry) map[string]int {
	res := make(map[string]int)

	for entry := range entries {
		res[entry.GetPath()] = entry.GetCount()
		res[TOTAL] += entry.GetCount()
	}

	return res
}
