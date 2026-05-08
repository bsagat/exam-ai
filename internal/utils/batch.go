package util

func SplitIntoBatches(data []string, batchSize int) [][]string {
	var batches [][]string

	for batchSize < len(data) {
		data, batches = data[batchSize:], append(batches, data[0:batchSize:batchSize])
	}

	batches = append(batches, data)

	return batches
}
