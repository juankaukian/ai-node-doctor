package collect

const bytesPerGiB = 1024 * 1024 * 1024

func fillMemoryGiB(mem *MemoryInfo) {
	mem.TotalGiB = bytesToGiB(mem.TotalBytes)
	if mem.AvailableMemoryKnown {
		v := bytesToGiB(mem.AvailableBytes)
		mem.AvailableGiB = &v
	} else {
		mem.AvailableGiB = nil
	}
	mem.SwapTotalGiB = bytesToGiB(mem.SwapTotalBytes)
	mem.SwapUsedGiB = bytesToGiB(mem.SwapUsedBytes)
	if mem.TotalBytes > 0 && mem.AvailableBytes > 0 && mem.TotalBytes >= mem.AvailableBytes {
		mem.UsedGiB = bytesToGiB(mem.TotalBytes - mem.AvailableBytes)
	}
}

func bytesToGiB(v uint64) float64 {
	return float64(v) / bytesPerGiB
}
